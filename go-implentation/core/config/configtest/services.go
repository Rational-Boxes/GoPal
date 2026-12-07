package configtest

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// standardCountryCodes are the keys of CountryManager::getStandardList() in Drupal
// 11.4.14, in order (read from the reference site).
const standardCountryCodes = "AF AL DZ AS AD AO AI AQ AG AR AM AW AC AU AT AZ BS BH BD BB BY BE BZ BJ BM BT BO BA BW BV BR IO VG BN BG BF BI KH CM CA IC CV BQ KY CF EA TD CL CN CX CP CC CO KM CG CD CK CR HR CU CW CY CZ CI DK DG DJ DM DO EC EG SV GQ ER EE SZ ET FK FO FJ FI FR GF PF TF GA GM GE DE GH GI GR GL GD GP GU GT GG GN GW GY HT HM HN HK HU IS IN ID IR IQ IE IM IL IT JM JP JE JO KZ KE KI XK KW KG LA LV LB LS LR LY LI LT LU MO MG MW MY MV ML MT MH MQ MR MU YT MX FM MD MC MN ME MS MA MZ MM NA NR NP NL AN NC NZ NI NE NG NU NF MP KP MK NO OM QO PK PW PS PA PG PY PE PH PN PL PT PR QA RO RU RW RE WS SM CQ SA SN RS SC SL SG SX SK SI SB SO ZA GS KR SS ES LK BL SH KN LC MF PM VC SD SR SJ SE CH SY ST TW TJ TZ TH TL TG TK TO TT TA TN TM TC TV TR UM VI UG UA AE GB US UY UZ VU VA VE VN WF EH YE ZM ZW AX"

// CountryManager is the country_manager service over the standard list. adapt: the
// country names are not needed by the constraints, so each code maps to itself.
type CountryManager struct{}

// List is getList().
func (CountryManager) List() *phparray.Array {
	out := phparray.New()
	for _, c := range strings.Fields(standardCountryCodes) {
		out.Set(c, c)
	}
	return out
}

// StreamWrapperManager is the stream_wrapper_manager service of a kernel test: the public
// and temporary schemes are registered.
type StreamWrapperManager struct{}

// IsValidScheme is isValidScheme().
func (StreamWrapperManager) IsValidScheme(scheme string) bool {
	return scheme == "public" || scheme == "temporary"
}

// PluginManagerStub is a plugin manager of a kernel test: plugin ID => definition.
// adapt: Gopal has no ports of these plugin managers; the tests only ask whether a plugin
// exists.
type PluginManagerStub map[string]*phparray.Array

// PluginDefinition is getDefinition($plugin_id, FALSE).
func (m PluginManagerStub) PluginDefinition(id string) any {
	if d, ok := m[id]; ok {
		return d
	}
	return nil
}
