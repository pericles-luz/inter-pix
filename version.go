package interpix

// Version is the current version of the SDK
const Version = "0.1.0"

// UserAgent returns the User-Agent string for HTTP requests
func UserAgent() string {
	return "inter-pix-go/" + Version
}
