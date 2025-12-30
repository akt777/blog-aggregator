package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// struct to store json data
type Config struct {
	DBUrl 			string 		`json:"db_url"`
	CurrentUser 	string 		`json:"current_user_name"`
}

// json file location path
const jsonFile = ".gatorconfig.json"
// Read() reads a json file in the home directory
// uses that data to crete a config record
// return the created config
func Read() (Config, error){
	var cfg Config
	path, err := getConfigFilePath()
	if err != nil {
		return cfg, err
	}
	file, err := os.Open(path)
	if err != nil {
		return cfg, fmt.Errorf("failed to open file %v, error: %v", file, err)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return cfg, fmt.Errorf("failed to read file: %v", err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("failed to unmarshal data: %v", err)
	}
	return cfg, nil
}

// SetUser() is a method on type Config 
// it marshals the config record into json
// writes the config data into json file
// return any errors id encountered
func (cfg *Config) SetUser(name string) error {
	cfg.CurrentUser = name
	path, _ := getConfigFilePath()
	data, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("error in marshaling data: %v", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("error writing to file: %v", err)
	}
	return nil
}

// func getConfigFilePath() returns the json file path
// along with an error is if any
func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	path := homeDir + "/" + jsonFile
	return path, nil
}
