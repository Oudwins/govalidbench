package stringcheck

import z "github.com/Oudwins/zog"

// Before v0.22, the first issue was also stored under an alias.
// Return each issue to the pool only once.
func objectOK(issues z.ZogIssueMap) bool {
	if len(issues) == 0 {
		return true
	}
	delete(issues, "$first")
	z.Issues.CollectMap(issues)
	return false
}
