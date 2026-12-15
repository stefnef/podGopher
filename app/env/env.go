package env

import (
	"os"
	"strconv"
)
import "github.com/joho/godotenv"

type Name string

func (key Name) GetValue() string {
	return os.Getenv(string(key))
}

func (key Name) GetBoolean() bool {
	var value, err = strconv.ParseBool(key.GetValue())
	if err != nil {
		panic(err)
	}
	return value
}

func Load(filename string) error {
	return godotenv.Load(filename)
}

const (
	DBName              Name = "DBName"
	DBUser              Name = "DBUser"
	DBPassword          Name = "DBPassword"
	DBHost              Name = "DBHost"
	DBPort              Name = "DBPort"
	MigrationDir        Name = "MigrationDir"
	AdminUser           Name = "AdminUser"
	AdminPassword       Name = "AdminPassword"
	MockBearerAuth      Name = "MockBearerAuth"
	CredentialService   Name = "CredentialService"
	OAuth2Domain        Name = "OAuth2Domain"
	OAuth2ClientId      Name = "OAuth2ClientId"
	OAuth2ClientSecret  Name = "OAuth2ClientSecret"
	OAuth2Database      Name = "OAuth2Database"
	OAuth2Audience      Name = "OAuth2Audience"
	OAuth2UsernameClaim Name = "OAuth2UsernameClaim"
)
