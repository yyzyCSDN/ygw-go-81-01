package main

type Config struct {
	Addr    string
	DataDir string
	WebDir  string
}

func DefaultConfig() Config {
	return Config{
		Addr:    "0.0.0.0:8090",
		DataDir: "./data",
		WebDir:  "./web",
	}
}
