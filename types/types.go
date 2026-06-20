package types

type Config struct {
	Token string   `json:"token"`
	Keys  []SSHKey `json:"ssh_keys"`
}

type SSHKey struct {
	Name string `json:"name"`
	Key  string `json:"key"`
}
