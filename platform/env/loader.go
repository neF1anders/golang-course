package env

import (
	"log/slog"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

func MustLoad(path string, cfg any) {
	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		slog.Error("cannot read config", "path", path, "error", err)
		os.Exit(1)
	}
}
