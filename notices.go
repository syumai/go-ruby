package ruby

import (
	"embed"
	"io/fs"
)

//go:embed LICENSE LICENSE-* LICENSE.* DISTRIBUTION.md ruby.sha256 licenses
var distributionFiles embed.FS

// DistributionFiles returns the embedded interpreter notices and build identity.
// Applications must also account for independently shipped code and assets.
func DistributionFiles() fs.FS { return distributionFiles }
