package dbdata

import (
    "time"
)

// ClientDevice 保存客户端注册信息和授权状态
type ClientDevice struct {
    Id         int       `json:"id" xorm:"pk autoincr not null"`
    ClientUUID string    `json:"client_uuid" xorm:"varchar(128) unique"`
    Hostname   string    `json:"hostname" xorm:"varchar(255)"`
    OS         string    `json:"os" xorm:"varchar(255)"`
    Mac        string    `json:"mac" xorm:"varchar(64) index"`
    IP         string    `json:"ip" xorm:"varchar(64)"`
    Info       string    `json:"info" xorm:"Text"`
    Status     string    `json:"status" xorm:"varchar(32)"`
    CreatedAt  time.Time `json:"created_at" xorm:"DateTime created"`
}

// AddClientDevice 插入新客户端记录
func AddClientDevice(c *ClientDevice) error {
    return Add(c)
}

// GetClientDeviceByUUID 根据 client_uuid 查询
func GetClientDeviceByUUID(uuid string) (*ClientDevice, error) {
    v := &ClientDevice{}
    err := One("ClientUUID", uuid, v)
    if err != nil {
        return nil, err
    }
    return v, nil
}

// GetClientDeviceByMac 根据 mac 查询（返回第一个匹配）
func GetClientDeviceByMac(mac string) (*ClientDevice, error) {
    v := &ClientDevice{}
    err := One("Mac", mac, v)
    if err != nil {
        return nil, err
    }
    return v, nil
}

// UpdateClientStatus 更新客户端状态字段
func UpdateClientStatus(uuid, status string) error {
    v := &ClientDevice{ClientUUID: uuid}
    return Update("ClientUUID", uuid, &ClientDevice{Status: status})
}
