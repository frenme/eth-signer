package version

const (
	Version = "1.0.0"
	BuildDate = "2021-10-22"
	CommitHash = "unknown"
)

func GetVersion() string {
	return Version
}

func GetBuildInfo() string {
	return "Version: " + Version + ", Build Date: " + BuildDate
}