package internal

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/syumai/rubywasm2go/base"
)

// Only files reviewed for resource-free initialization may run before
// cloning. Never resolve require against application directories here.
const RackLib = "/vendor/rack-3.2.9/lib"

var rackBootFiles = map[string]string{
	"rack.rb":           "9dbb02dfaf2fe254aeb4316f293abbec289fe589210e80a60e1ef3f47daa612d",
	"rack/builder.rb":   "f0e8f7d2dd77011fdc6a35c1368ad3912402877afa264bc057b8ee0cc08a588b",
	"rack/constants.rb": "08123d97e80763288c886c58f7051864855a6f7484d01c9f61e1c35cbc67a965",
	"rack/urlmap.rb":    "93f37d8ffb6275867a8962300f8d05e34d51f30f71351470a6656fc490875a9c",
	"rack/version.rb":   "4a95b25ae4cafe2b9bdab472378e0de3ccb93cbf681fb698e6da40f61a13ec50",
}

// CheckRackPaths refuses an image that would change normal require
// precedence by preloading a feature ahead of a project override.
func CheckRackPaths(source fs.FS, paths []string) error {
	if source != nil {
		for _, dir := range paths {
			if dir == RackLib {
				return nil
			}
			for file := range rackBootFiles {
				name := strings.TrimPrefix(path.Join("/", dir, file), "/")
				info, err := fs.Stat(source, name)
				if err == nil && !info.IsDir() {
					return fmt.Errorf("Rack preload: /%s shadows %s/%s, use -snapshot 1", name, RackLib, file)
				}
				if err != nil && !errors.Is(err, fs.ErrNotExist) {
					return fmt.Errorf("Rack preload: %w", err)
				}
			}
		}
	}
	return errors.New("Rack preload requires " + RackLib)
}

func (r *Reactor) preloadRack(ctx context.Context, source fs.FS) error {
	if _, err := fs.Stat(source, ".gruby-bundle.rb"); !errors.Is(err, fs.ErrNotExist) {
		return errors.New("Rack preload excludes Bundler setup")
	}
	mem := r.files.(*guestFS).FS.(*base.MemFS)
	for file, want := range rackBootFiles {
		name := RackLib[1:] + "/" + file
		b, err := fs.ReadFile(source, name)
		if err != nil {
			return fmt.Errorf("Rack preload: %w", err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != want {
			return fmt.Errorf("Rack preload: unverified %s", name)
		}
		if err := mem.WriteFile(name, b, 0644); err != nil {
			return err
		}
	}
	// Rack autoloads URLMap by feature name during builder initialization.
	result, err := r.Eval(ctx, `require '/usr/local/lib/ruby/4.1.0/session.rb'
require 'rubygems'
$LOAD_PATH.unshift('`+RackLib+`')
require 'rack'
require 'rack/builder'
$LOAD_PATH.shift
nil`, "(rack preload)", false)
	if err != nil {
		return err
	}
	if result != "vnil" {
		return fmt.Errorf("Rack preload: %s", result)
	}
	return nil
}
