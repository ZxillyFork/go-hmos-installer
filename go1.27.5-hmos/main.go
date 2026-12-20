// Copyright 2026 The go-hmos Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The go1.27.5-hmos command builds an experimental OpenHarmony Go fork.
// Install using github.com/ZxillyFork/go-hmos-installer/go1.27.5-hmos.
package main

import "github.com/ZxillyFork/go-hmos-installer/internal/toolchain"

func main() {
	toolchain.Main(toolchain.Version{
		Name:      "go1.27.5-hmos",
		Commit:    "843b1bf95be2feb536f5dd838117eda72fc22cf0",
		GOVersion: "go1.27.5-hmos-devel",
	})
}
