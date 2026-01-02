package core

import (
	"github.com/seaung/nikto-go/internal/types"
)

func ParseTargets(targetStr string, ports string, ssl bool, root string) ([]*types.Target, error) {
	return types.ParseTargets(targetStr, ports, ssl, root)
}
