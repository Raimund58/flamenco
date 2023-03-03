//go:build mage

package main

import "context"

func Check(ctx context.Context) error {
	r := NewRunner(ctx)
	r.Run("go", "vet", "./...")
	r.Run("go", "run", "golang.org/x/vuln/cmd/govulncheck", "./...")
	r.Run("go", "run", "honnef.co/go/tools/cmd/staticcheck", "./...")
	return r.Wait()
}
