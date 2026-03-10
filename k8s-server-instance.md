适配k8s环境部署：
    k8s部署时本主程序将作为一个operator角色，
    实现对单个vpn服务实例的子网分配能力，确保多实例网段不冲突，26位掩码（pod启动时初始化脚本通过api触发分配）
    每创建一个vpn服务（statefulset）时都必须要指定唯一的namespace
    生成的ca、客户端证书等需要持久化存储的内容存入数据库
    vpn服务pod启动时使用脚本从数据库中去取ca证书等服务端必要的内容写入文件
    使用主机网络，监听的管理端口号也是pod启动用脚本跟operator申请，opeartor 需记录到数据库，服务端口从31194开始申请
    需要周期性从所有pod实例收集vpn状态信息写入缓存（内存），注意展示时要展示同一个statefulset下实例的信息
    提供快速创建lb或nodeport 类型的service入口，支持自定义annotations 和 lable ,需要保证local转发流量和会话粘性