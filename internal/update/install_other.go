//go:build !linux

package update

import "errors"

// Only Linux has SuperSIM as a package.
func SetProgram(string) bool             { return false }
func PackageFile(string, Release) string { return "" }
func InstallPackage(string) error        { return errors.ErrUnsupported }
func Start(string, ...string) error      { return errors.ErrUnsupported }
