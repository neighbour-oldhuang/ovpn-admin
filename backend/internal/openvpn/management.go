package openvpn

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// ManagementClient OpenVPN Management Interface 客户端
type ManagementClient struct {
	host   string
	port   int
	conn   net.Conn
	mu     sync.Mutex
	events chan Event
}

type Event struct {
	Type string
	Data map[string]interface{}
}

func NewManagementClient(host string, port int) *ManagementClient {
	return &ManagementClient{
		host:   host,
		port:   port,
		events: make(chan Event, 100),
	}
}

func (m *ManagementClient) Connect() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", m.host, m.port), 5*time.Second)
	if err != nil {
		return err
	}
	m.conn = conn
	
	// 设置读取超时
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	
	// 读取欢迎消息
	reader := bufio.NewReader(conn)
	for i := 0; i < 10; i++ { // 最多读10行
		line, err := reader.ReadString('\n')
		if err != nil {
			// 超时或EOF都继续
			break
		}
		// 读到 >INFO:OpenVPN Management Interface 就可以了
		if strings.Contains(line, "OpenVPN Management Interface") {
			break
		}
	}
	
	// 清除超时
	conn.SetReadDeadline(time.Time{})
	
	return nil
}

func (m *ManagementClient) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.conn != nil {
		return m.conn.Close()
	}
	return nil
}

func (m *ManagementClient) sendCommand(cmd string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.conn == nil {
		return "", fmt.Errorf("not connected")
	}

	// 设置超时
	m.conn.SetDeadline(time.Now().Add(5 * time.Second))
	defer m.conn.SetDeadline(time.Time{})

	_, err := m.conn.Write([]byte(cmd + "\n"))
	if err != nil {
		return "", err
	}

	// 直接读取响应,不依赖 readLoop
	reader := bufio.NewReader(m.conn)
	var response strings.Builder

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		line = strings.TrimSpace(line)
		
		// status 命令的结束标记
		if line == "END" {
			return response.String(), nil
		}
		
		// 其他命令的响应
		if strings.HasPrefix(line, "SUCCESS:") || strings.HasPrefix(line, "ERROR:") {
			response.WriteString(line)
			return response.String(), nil
		}
		
		response.WriteString(line + "\n")
	}
}

func (m *ManagementClient) readResponse() (string, error) {
	reader := bufio.NewReader(m.conn)
	var response strings.Builder

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		line = strings.TrimSpace(line)
		
		if strings.HasPrefix(line, "SUCCESS:") || strings.HasPrefix(line, "ERROR:") {
			response.WriteString(line)
			return response.String(), nil
		}
		if line == "END" {
			return response.String(), nil
		}
		response.WriteString(line + "\n")
	}
}

func (m *ManagementClient) readLoop() {
	reader := bufio.NewReader(m.conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		
		if strings.HasPrefix(line, ">") {
			m.handleEvent(line)
		}
	}
}

func (m *ManagementClient) handleEvent(line string) {
	parts := strings.SplitN(line[1:], ":", 2)
	if len(parts) != 2 {
		return
	}

	event := Event{
		Type: parts[0],
		Data: make(map[string]interface{}),
	}

	switch parts[0] {
	case "CLIENT":
		m.parseClientEvent(parts[1], &event)
	case "BYTECOUNT_CLI":
		m.parseByteCountEvent(parts[1], &event)
	case "STATE":
		m.parseStateEvent(parts[1], &event)
	}

	select {
	case m.events <- event:
	default:
	}
}

func (m *ManagementClient) parseClientEvent(data string, event *Event) {
	fields := strings.Split(data, ",")
	if len(fields) >= 2 {
		event.Data["action"] = fields[0]
		event.Data["cid"] = fields[1]
	}
}

func (m *ManagementClient) parseByteCountEvent(data string, event *Event) {
	fields := strings.Split(data, ",")
	if len(fields) >= 3 {
		event.Data["cid"] = fields[0]
		event.Data["bytes_in"] = fields[1]
		event.Data["bytes_out"] = fields[2]
	}
}

func (m *ManagementClient) parseStateEvent(data string, event *Event) {
	fields := strings.Split(data, ",")
	if len(fields) >= 2 {
		event.Data["timestamp"] = fields[0]
		event.Data["state"] = fields[1]
	}
}

// GetStatus 获取服务器状态
func (m *ManagementClient) GetStatus() (string, error) {
	return m.sendCommand("status 3")
}

// KillClient 断开客户端
func (m *ManagementClient) KillClient(commonName string) error {
	_, err := m.sendCommand(fmt.Sprintf("kill %s", commonName))
	return err
}

// EnableByteCount 启用带宽统计
func (m *ManagementClient) EnableByteCount(interval int) error {
	_, err := m.sendCommand(fmt.Sprintf("bytecount %d", interval))
	return err
}

// GetVersion 获取版本信息
func (m *ManagementClient) GetVersion() (string, error) {
	return m.sendCommand("version")
}

// Signal 发送信号
func (m *ManagementClient) Signal(sig string) error {
	_, err := m.sendCommand(fmt.Sprintf("signal %s", sig))
	return err
}

// Events 返回事件通道
func (m *ManagementClient) Events() <-chan Event {
	return m.events
}

// ParseStatusOutput 解析 status 输出 (支持 status 3 格式)
func ParseStatusOutput(status string) []map[string]interface{} {
	var clients []map[string]interface{}
	lines := strings.Split(status, "\n")
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		
		// 跳过 HEADER 行
		if strings.HasPrefix(line, "HEADER") {
			continue
		}
		
		// status 3 格式: CLIENT_LIST 开头的行
		if !strings.HasPrefix(line, "CLIENT_LIST") {
			continue
		}
		
		// status 3 使用 tab 分隔
		fields := strings.Split(line, "\t")
		if len(fields) < 8 {
			continue
		}
		
		// CLIENT_LIST	Common Name	Real Address	Virtual Address	Virtual IPv6 Address	Bytes Received	Bytes Sent	Connected Since	Connected Since (time_t)	Username	Client ID	Peer ID
		client := map[string]interface{}{
			"common_name":     fields[1],
			"real_address":    fields[2],
			"virtual_address": fields[3],
			"bytes_received":  fields[5],
			"bytes_sent":      fields[6],
			"connected_since": fields[7],
		}
		clients = append(clients, client)
	}
	
	return clients
}
