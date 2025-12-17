package config

import "fmt"

type ConnectionConfig struct {
	Server   string
	Port     int
	UseSSL   bool
	Username string
	Password string
}

func NewConfig(server string, port int, useSSL bool, username, password string) *ConnectionConfig {
	return &ConnectionConfig{
		Server:   server,
		Port:     port,
		UseSSL:   useSSL,
		Username: username,
		Password: password,
	}
}

func (c *ConnectionConfig) Validate() error {
	if c.Server == "" {
		return fmt.Errorf("сервер не указан")
	}
	if c.Username == "" {
		return fmt.Errorf("имя пользователя не указано")
	}
	return nil
}

func (c *ConnectionConfig) GetAddress() string {
	return fmt.Sprintf("%s:%d", c.Server, c.Port)
}

func (c *ConnectionConfig) String() string {
	ssl := ""
	if c.UseSSL {
		ssl = " (SSL)"
	}
	return fmt.Sprintf("%s:%d%s", c.Server, c.Port, ssl)
}
