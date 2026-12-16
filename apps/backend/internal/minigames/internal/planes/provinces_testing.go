//go:build testing

package planes

import _ "embed"

// TestProvinces is shared by the plane and flag tests. Embedding the fixture
// keys both on its contents, so a new worktree can reuse their results.
//
//go:embed testdata/earth-2-provinces.json
var TestProvinces []byte
