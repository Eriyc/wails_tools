package bootstrap

import (
	"os"

	"github.com/Eriyc/rules_wails/pkg/wails3kit/updates/platform"
)

func MaybeRun() (bool, error) {
	return platform.MaybeRun(os.Args)
}
