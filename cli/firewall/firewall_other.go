//go:build !linux

package firewall

import "context"

func checkPlatform(context.Context, int) Result {
	return Result{}
}
