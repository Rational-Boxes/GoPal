package field

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// PluginSettingsBase is Drupal\Core\Field\PluginSettingsBase, the base of field widgets and
// formatters: settings merged with the plugin's defaults on first read, and third party
// settings by module. DefaultSettings is the static defaultSettings() of the plugin class
// (nil is FieldItemBase's empty array).
type PluginSettingsBase struct {
	DefaultSettings func() *phparray.Array

	settings              *phparray.Array
	thirdPartySettings    *phparray.Array
	defaultSettingsMerged bool
}

func (p *PluginSettingsBase) init() {
	if p.settings == nil {
		p.settings = phparray.New()
	}
	if p.thirdPartySettings == nil {
		p.thirdPartySettings = phparray.New()
	}
}

// Settings is getSettings().
func (p *PluginSettingsBase) Settings() *phparray.Array {
	p.init()
	if !p.defaultSettingsMerged {
		p.mergeDefaults()
	}
	return p.settings
}

// Setting is getSetting().
func (p *PluginSettingsBase) Setting(key string) any {
	p.init()
	if !p.defaultSettingsMerged && !p.settings.Has(key) {
		p.mergeDefaults()
	}
	return p.settings.Value(key)
}

func (p *PluginSettingsBase) mergeDefaults() {
	if p.DefaultSettings != nil {
		for k, v := range p.DefaultSettings().All() {
			if !p.settings.Has(k) {
				p.settings.Set(k, v)
			}
		}
	}
	p.defaultSettingsMerged = true
}

// SetSettings is setSettings().
func (p *PluginSettingsBase) SetSettings(settings *phparray.Array) *PluginSettingsBase {
	if settings == nil {
		settings = phparray.New()
	}
	p.settings = settings
	p.defaultSettingsMerged = false
	return p
}

// SetSetting is setSetting().
func (p *PluginSettingsBase) SetSetting(key string, value any) *PluginSettingsBase {
	p.init()
	p.settings.Set(key, value)
	return p
}

// ThirdPartySettings is getThirdPartySettings($module): every module's settings when
// module is "".
func (p *PluginSettingsBase) ThirdPartySettings(module string) *phparray.Array {
	p.init()
	if module != "" {
		if s, ok := p.thirdPartySettings.Value(module).(*phparray.Array); ok {
			return s
		}
		return phparray.New()
	}
	return p.thirdPartySettings
}

// ThirdPartySetting is getThirdPartySetting().
func (p *PluginSettingsBase) ThirdPartySetting(module, key string, def any) any {
	if v := p.ThirdPartySettings(module).Value(key); v != nil {
		return v
	}
	return def
}

// SetThirdPartySetting is setThirdPartySetting().
func (p *PluginSettingsBase) SetThirdPartySetting(module, key string, value any) *PluginSettingsBase {
	p.init()
	s, ok := p.thirdPartySettings.Value(module).(*phparray.Array)
	if !ok {
		s = phparray.New()
		p.thirdPartySettings.Set(module, s)
	}
	s.Set(key, value)
	return p
}

// UnsetThirdPartySetting is unsetThirdPartySetting().
func (p *PluginSettingsBase) UnsetThirdPartySetting(module, key string) *PluginSettingsBase {
	p.init()
	if s, ok := p.thirdPartySettings.Value(module).(*phparray.Array); ok {
		s.Delete(key)
		if s.Len() == 0 {
			p.thirdPartySettings.Delete(module)
		}
	}
	return p
}

// ThirdPartyProviders is getThirdPartyProviders().
func (p *PluginSettingsBase) ThirdPartyProviders() []string {
	p.init()
	out := []string{}
	for _, k := range p.thirdPartySettings.Keys() {
		out = append(out, phparray.ScalarString(k))
	}
	return out
}

// CalculateDependencies is calculateDependencies(): the third party modules.
func (p *PluginSettingsBase) CalculateDependencies() *phparray.Array {
	p.init()
	if p.thirdPartySettings.Len() > 0 {
		modules := phparray.New()
		for _, k := range p.thirdPartySettings.Keys() {
			modules.Append(k)
		}
		return phparray.Of("module", modules)
	}
	return phparray.New()
}

// OnDependencyRemoval is onDependencyRemoval(): the removed modules' third party settings
// go.
func (p *PluginSettingsBase) OnDependencyRemoval(dependencies *phparray.Array) bool {
	p.init()
	modules, _ := dependencies.Value("module").(*phparray.Array)
	if p.thirdPartySettings.Len() == 0 || !phparray.ToBool(modules) {
		return false
	}
	old := p.thirdPartySettings.Len()
	for _, m := range modules.Values() {
		p.thirdPartySettings.Delete(m)
	}
	return old != p.thirdPartySettings.Len()
}
