package repository

import (
	"fmt"
	"ovpn-admin/internal/model"
	"gorm.io/gorm"
)

type ServerRepository struct {
	db *gorm.DB
}

func NewServerRepository(db *gorm.DB) *ServerRepository {
	return &ServerRepository{db: db}
}

func (r *ServerRepository) Create(server *model.ServerInstance) error {
	return r.db.Create(server).Error
}

func (r *ServerRepository) Update(server *model.ServerInstance) error {
	return r.db.Save(server).Error
}

func (r *ServerRepository) GetByID(id uint) (*model.ServerInstance, error) {
	var server model.ServerInstance
	err := r.db.First(&server, id).Error
	return &server, err
}

func (r *ServerRepository) List() ([]model.ServerInstance, error) {
	var servers []model.ServerInstance
	err := r.db.Find(&servers).Error
	return servers, err
}

func (r *ServerRepository) Delete(id uint) error {
	return r.db.Delete(&model.ServerInstance{}, id).Error
}

type ClientRepository struct {
	db *gorm.DB
}

func NewClientRepository(db *gorm.DB) *ClientRepository {
	return &ClientRepository{db: db}
}

func (r *ClientRepository) Create(client *model.Client) error {
	return r.db.Create(client).Error
}

func (r *ClientRepository) Update(client *model.Client) error {
	return r.db.Save(client).Error
}

func (r *ClientRepository) GetByID(id uint) (*model.Client, error) {
	var client model.Client
	err := r.db.First(&client, id).Error
	return &client, err
}

func (r *ClientRepository) ListByServer(serverID uint) ([]model.Client, error) {
	var clients []model.Client
	err := r.db.Where("server_id = ?", serverID).Find(&clients).Error
	return clients, err
}

func (r *ClientRepository) ListByK8sServer(k8sServerID uint) ([]*model.Client, error) {
	var clients []*model.Client
	err := r.db.Where("k8s_server_id = ?", k8sServerID).Find(&clients).Error
	return clients, err
}

func (r *ClientRepository) Delete(id uint) error {
	return r.db.Delete(&model.Client{}, id).Error
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Where("username = ?", username).First(&user).Error
	return &user, err
}

func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

type AuditLogRepository struct {
	db *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(log *model.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *AuditLogRepository) List(limit, offset int) ([]model.AuditLog, error) {
	var logs []model.AuditLog
	err := r.db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs).Error
	return logs, err
}

type K8sServerRepository struct {
	db *gorm.DB
}

func NewK8sServerRepository(db *gorm.DB) *K8sServerRepository {
	return &K8sServerRepository{db: db}
}

func (r *K8sServerRepository) Create(server *model.K8sServerInstance) error {
	return r.db.Create(server).Error
}

func (r *K8sServerRepository) Update(server *model.K8sServerInstance) error {
	return r.db.Save(server).Error
}

func (r *K8sServerRepository) GetByID(id uint) (*model.K8sServerInstance, error) {
	var server model.K8sServerInstance
	err := r.db.First(&server, id).Error
	return &server, err
}

func (r *K8sServerRepository) List() ([]*model.K8sServerInstance, error) {
	var servers []*model.K8sServerInstance
	err := r.db.Find(&servers).Error
	return servers, err
}

func (r *K8sServerRepository) Delete(id uint) error {
	return r.db.Delete(&model.K8sServerInstance{}, id).Error
}

func (r *K8sServerRepository) GetServiceExternalIP(namespace, serviceName string) (string, error) {
	// 这个方法需要 K8s 客户端，暂时返回占位符
	// 实际实现应该在 K8sServerService 中
	return "", fmt.Errorf("not implemented")
}

