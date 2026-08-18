package snipeitrestapisdkconfig

// Environment type defines the available API environments.
type Environment string

// Environment constants define the available base URLs for different deployment environments.
// Use these constants when configuring the SDK client.
const (
	DefaultEnvironment Environment = "https://develop.snipeitapp.com/api/v1"
	DevelopEnvironment Environment = "https://develop.snipeitapp.com/api/v1"
)
