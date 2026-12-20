// Package buildinfo holds the version stamped into the binaries at build time.
package buildinfo

// Version is set by the build (-ldflags "-X .../buildinfo.Version=1.2.3").
// Local builds without a version keep "dev".
var Version = "dev"
