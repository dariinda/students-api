package config

import (
	"flag"
	"log"
	"os"
	"github.com/ilyakaznacheev/cleanenv"
)

// go struct with tags which tells us 
// here if yaml is configurable then parser can look for env variables.
type HTTPServer struct {
	Address string `yaml:"address" env-required:"true"`
}

// `` : These are called struct tags which are written inside. 
// these helps us to parse yaml and map things accordingly
// env-default:"production" -> this sets the env default as production
//                             if any env is not given

type Config struct {
	Env         string `yaml:"env" env:"ENV" env-required:"true" `
	StoragePath string `yaml:"storage_path" env_required:"true"`
	HTTPServer  `yaml:"http_server"`
}

func MustLoad() *Config {
	var configPath string

	configPath = os.Getenv("CONFIG_PATH")

	if configPath == ""{
		flags := flag.String("config","","path to the configuration file")
		flag.Parse()
		
		configPath = *flags

		if(configPath==""){
			log.Fatal("Config path is not set")
		}
	}

	if _, err:=os.Stat(configPath); os.IsNotExist(err){
		log.Fatalf("Config file does not exsit: %s", configPath)
	}

	var cfg Config
	err:=cleanenv.ReadConfig(configPath, &cfg)
	if err!=nil{
		log.Fatalf("Can not read config file: %s", err.Error())
	}

	return &cfg
}
/*
What all things we are doing here :
-Check CONFIG_PATH env var → if set, use it.
-Else, check -config CLI flag.
-If still empty → crash.
-Validate file exists.
-Parse YAML → struct.
-Return ready-to-use configuration object for rest of app.
*/