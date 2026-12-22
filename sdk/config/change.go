// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package config

// Change holds independent read-only snapshots for a hot update. The SDK publishes New after the callback succeeds.
type Change struct {
	PreviousRevision uint64
	Revision         uint64
	Old              Config
	New              Config
	ChangedPaths     []string
}
