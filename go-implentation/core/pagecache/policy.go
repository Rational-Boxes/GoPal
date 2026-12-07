// Package pagecache is Drupal\Core\PageCache (Drupal 11.4.14): the request and response
// policies that decide whether a response may be cached (by the page cache, and by
// FinishResponseSubscriber when it sets the Cache-Control header). Its tests are ported from
// core/tests/Drupal/Tests/Core/PageCache.
package pagecache

import (
	"errors"
	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// The results of a policy check; "" is PHP's NULL (no opinion).
const (
	// Allow is RequestPolicyInterface::ALLOW.
	Allow = "allow"
	// Deny is RequestPolicyInterface::DENY and ResponsePolicyInterface::DENY.
	Deny = "deny"
)

// RequestPolicy is RequestPolicyInterface: Allow, Deny or "".
type RequestPolicy interface {
	Check(request *routing.Request) (string, error)
}

// ResponsePolicy is ResponsePolicyInterface: Deny or "".
type ResponsePolicy interface {
	Check(response *httpfoundation.Response, request *routing.Request) (string, error)
}

// ErrUnexpectedValue is the UnexpectedValueException of a chain whose rule returned
// something else than its interface allows.
var ErrUnexpectedValue = errors.New("pagecache: unexpected policy result")

// ChainRequestPolicy is ChainRequestPolicy: Deny when a rule denies, Allow when a rule
// allows and none denies, "" otherwise.
type ChainRequestPolicy struct {
	rules []RequestPolicy
}

// Check is check().
func (c *ChainRequestPolicy) Check(request *routing.Request) (string, error) {
	final := ""
	for _, rule := range c.rules {
		result, err := rule.Check(request)
		if err != nil {
			return "", err
		}
		switch result {
		case Deny:
			return result, nil
		case Allow:
			final = result
		case "":
		default:
			return "", errors.Join(ErrUnexpectedValue, errors.New("Return value of RequestPolicyInterface::check() must be one of RequestPolicyInterface::ALLOW, RequestPolicyInterface::DENY or NULL"))
		}
	}
	return final, nil
}

// AddPolicy is addPolicy().
func (c *ChainRequestPolicy) AddPolicy(policy RequestPolicy) *ChainRequestPolicy {
	c.rules = append(c.rules, policy)
	return c
}

// ChainResponsePolicy is ChainResponsePolicy: Deny when a rule denies, "" otherwise.
type ChainResponsePolicy struct {
	rules []ResponsePolicy
}

// Check is check().
func (c *ChainResponsePolicy) Check(response *httpfoundation.Response, request *routing.Request) (string, error) {
	for _, rule := range c.rules {
		result, err := rule.Check(response, request)
		if err != nil {
			return "", err
		}
		switch result {
		case Deny:
			return result, nil
		case "":
		default:
			return "", errors.Join(ErrUnexpectedValue, errors.New("Return value of ResponsePolicyInterface::check() must be one of ResponsePolicyInterface::DENY or NULL"))
		}
	}
	return "", nil
}

// AddPolicy is addPolicy().
func (c *ChainResponsePolicy) AddPolicy(policy ResponsePolicy) *ChainResponsePolicy {
	c.rules = append(c.rules, policy)
	return c
}

// SessionConfiguration is the part of SessionConfigurationInterface NoSessionOpen uses.
type SessionConfiguration interface {
	HasSession(r *http.Request) bool
}

// NewDefaultRequestPolicy is new DefaultRequestPolicy($session_configuration): the CLI or
// an unsafe method denies, a request without a session cookie allows.
func NewDefaultRequestPolicy(sessionConfiguration SessionConfiguration) *ChainRequestPolicy {
	c := &ChainRequestPolicy{}
	c.AddPolicy(&CommandLineOrUnsafeMethod{})
	c.AddPolicy(&NoSessionOpen{SessionConfiguration: sessionConfiguration})
	return c
}

// CommandLineOrUnsafeMethod is RequestPolicy\CommandLineOrUnsafeMethod.
type CommandLineOrUnsafeMethod struct {
	// IsCLI is isCli() (PHP_SAPI === 'cli'); nil is false, as for a request Gopal serves.
	IsCLI func() bool
}

// Check is check(): Deny on the command line or for a method that is not cacheable.
func (p *CommandLineOrUnsafeMethod) Check(request *routing.Request) (string, error) {
	cli := p.IsCLI != nil && p.IsCLI()
	if cli || !isMethodCacheable(request) {
		return Deny, nil
	}
	return "", nil
}

// isMethodCacheable is Request::isMethodCacheable(): GET or HEAD.
func isMethodCacheable(request *routing.Request) bool {
	return request.IsMethod(http.MethodGet) || request.IsMethod(http.MethodHead)
}

// NoSessionOpen is RequestPolicy\NoSessionOpen.
type NoSessionOpen struct {
	SessionConfiguration SessionConfiguration
}

// Check is check(): Allow when the request has no session.
func (p *NoSessionOpen) Check(request *routing.Request) (string, error) {
	if !p.SessionConfiguration.HasSession(request.HTTP) {
		return Allow, nil
	}
	return "", nil
}

// KillSwitch is ResponsePolicy\KillSwitch (page_cache_kill_switch).
type KillSwitch struct {
	kill bool
}

// Check is check().
func (k *KillSwitch) Check(*httpfoundation.Response, *routing.Request) (string, error) {
	if k.kill {
		return Deny, nil
	}
	return "", nil
}

// Trigger is trigger(): no response of this request is cached.
func (k *KillSwitch) Trigger() { k.kill = true }

// NoServerError is ResponsePolicy\NoServerError.
type NoServerError struct{}

// Check is check(): Deny for a 5xx response.
func (NoServerError) Check(response *httpfoundation.Response, _ *routing.Request) (string, error) {
	if response.IsServerError() {
		return Deny, nil
	}
	return "", nil
}

// DenyNoCacheRoutes is ResponsePolicy\DenyNoCacheRoutes.
type DenyNoCacheRoutes struct {
	RouteMatch routing.RouteMatchInterface
}

// Check is check(): Deny when the route has the no_cache option.
func (p *DenyNoCacheRoutes) Check(*httpfoundation.Response, *routing.Request) (string, error) {
	if route := p.RouteMatch.RouteObject(); route != nil && phparray.ToBool(route.Option("no_cache")) {
		return Deny, nil
	}
	return "", nil
}
