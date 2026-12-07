/** ISO 3166-1 alpha-2 regions for phone-number parsing. Common ones for this family come first. */
export const COMMON_REGIONS = ['IN', 'NL', 'US', 'GB', 'AE', 'SG', 'AU', 'CA', 'DE'] as const

const ALL_CODES =
  'AD AE AF AG AI AL AM AO AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GT GU GW GY HK HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG US UY UZ VA VC VE VG VI VN VU WF WS XK YE YT ZA ZM ZW'.split(
    ' ',
  )

let displayNames: Intl.DisplayNames | null | undefined

/** English country name for an ISO code, falling back to the code itself. */
export function regionName(code: string): string {
  if (displayNames === undefined) {
    try {
      displayNames = new Intl.DisplayNames(['en'], { type: 'region' })
    } catch {
      displayNames = null
    }
  }
  try {
    return displayNames?.of(code.toUpperCase()) ?? code
  } catch {
    return code
  }
}

/** Flag emoji built from the two regional-indicator symbols of an ISO code ("IN" → 🇮🇳). */
export function flagEmoji(code: string | null | undefined): string {
  if (!code || !/^[A-Za-z]{2}$/.test(code)) return '🏳️'
  const base = 0x1f1e6
  return String.fromCodePoint(...code.toUpperCase().split('').map((c) => base + c.charCodeAt(0) - 65))
}

const common = new Set<string>(COMMON_REGIONS)

/** Every other region, sorted by English name. */
export const OTHER_REGIONS: string[] = ALL_CODES.filter((c) => !common.has(c)).sort((a, b) => regionName(a).localeCompare(regionName(b)))
