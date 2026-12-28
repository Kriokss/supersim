package engine

import "io"

// startTun creates the SuperSIM card inside this process. The Windows build
// already runs as admin (see the exe manifest).
func startTun(socksPort int, blockQUIC bool, exclude ...string) (io.Closer, error) {
	return startBox(socksPort, blockQUIC, exclude...)
}
