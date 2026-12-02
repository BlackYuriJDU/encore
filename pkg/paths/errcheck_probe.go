package paths

import "encoding/json"

// errcheckProbe is a temporary probe used to verify that the restored static
// analysis gate fails on an unchecked error. It is removed before the PR.
func errcheckProbe() {
	json.Unmarshal([]byte("{}"), &struct{}{})
}
