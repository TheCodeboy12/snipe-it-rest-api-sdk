package snipeitrestapisdk

import (
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/clients/rest/hooks"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/configmanager"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
	"time"
)

// SnipeItRestAPISDK is the main SDK client that provides access to all service endpoints.
// It manages configuration, authentication, and service instances with centralized settings.
type SnipeItRestAPISDK struct {
	SnipeItRestAPISDK1 *snipeitrestapisdk1.Service
	manager            *configmanager.ConfigManager
}

func NewSnipeItRestAPISDK(config Config) *SnipeItRestAPISDK {
	snipeItRestApisdk1 := snipeitrestapisdk1.NewService()

	manager := configmanager.NewConfigManager(config)
	hook := hooks.NewDefaultHook()
	snipeItRestApisdk1.WithConfigManager(manager)
	snipeItRestApisdk1.WithHook(hook)

	return &SnipeItRestAPISDK{
		SnipeItRestAPISDK1: snipeItRestApisdk1,
		manager:            manager,
	}
}

func (s *SnipeItRestAPISDK) SetBaseURL(baseURL string) {
	s.manager.SetBaseURL(baseURL)
}

func (s *SnipeItRestAPISDK) SetTimeout(timeout time.Duration) {
	s.manager.SetTimeout(timeout)
}

func (s *SnipeItRestAPISDK) SetAccessToken(accessToken string) {
	s.manager.SetAccessToken(accessToken)
}

// SetEnvironment configures the SDK to use the specified environment's base URL.
func (s *SnipeItRestAPISDK) SetEnvironment(environment Environment) {
	s.manager.SetBaseURL(string(environment))
}

// c029837e0e474b76bc487506e8799df5e3335891efe4fb02bda7a1441840310c
