package models

import "time"

type UsmSecurityParams struct {
	// UsmUser SNMPv3用户名
	UsmUser *string `gorm:"column:usm_user;type:varchar(255)"`
	// UsmAuthProtocol SNMPv3用户认证协议
	//
	// 1: NoAuth 2: MD5 3: SHA 4: SHA224 5: SHA256 6: SHA384 7: SHA512
	UsmAuthProtocol *string `gorm:"column:usm_auth_protocol;type:varchar(255)"`
	// UsmAuthPassphrase SNMPv3用户认证密码
	UsmAuthPassphrase *string `gorm:"column:usm_auth_passphrase;type:varchar(255)"`
	// UsmPrivProtocol SNMPv3用户隐私协议
	//
	// 1: NoPriv 2: DES 3: AES 4: AES192 5: AES192C 6: AES256 7: AES256C
	UsmPrivProtocol *string `gorm:"column:usm_priv_protocol;type:varchar(255)"`
	// UsmPrivPassphrase SNMPv3用户隐私密码
	UsmPrivPassphrase *string `gorm:"column:usm_priv_passphrase;type:varchar(255)"`
}

type Agent struct {
	Id uint `gorm:"primaryKey"`
	// Target 目标Agent的IP地址
	Target string `gorm:"not null;type:varchar(255)"`
	// Port 目标Agent的端口号
	Port uint16 `gorm:"not null;default=161"`
	// OSType 目标Agent的操作系统类型, 默认为linux(全部小写)
	OSType string `gorm:"default=linux;type:varchar(255);"`
	// RWCommunity 可写可读团体名称
	RWCommunity string `gorm:"column:rwcommunity;type:varchar(255);default:public;"`
	// ROCommunity 只读团体名称
	ROCommunity string `gorm:"not null;column:rocommunity;type:varchar(255);default:public;"`
	// Version SNMP版本, 1: v1, 2: v2c, 3: v3usm_auth_passphrase
	Version uint `gorm:"not null;default=2"`

	UsmSecurityParams // 在这里嵌入SNMP验证字段
	// Note 备注
	Note string
	// Online Agent是否在线; 每次程序启动都将异步启动扫描任务, 检查Agent是否在线
	Online bool `gorm:"default:false"`

	CreatedAt time.Time
}
