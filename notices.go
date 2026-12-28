package ruby

import (
	"embed"
	"io/fs"
)

//go:embed LICENSE LICENSE-* LICENSE.* DISTRIBUTION.md ruby.sha256 licenses
var distributionFiles embed.FS

// DistributionFiles returns the project license, dependency notices and build identity.
// LICENSE covers original go-ruby code. See DISTRIBUTION.md for bundled components.
// Applications must also account for independently shipped code and assets.
func DistributionFiles() fs.FS { return distributionFiles }
