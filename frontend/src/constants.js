// --- App Constants ---

const AGORA_STORE_NAME = "Agora Hobby";

// Toggle Agora Hobby in the store list and search UI.
export const AGORA_SEARCH_ENABLED = true;

export const PAGE_TITLE =
  "Gishath Fetch: MTG Price Checker for Singapore's LGS & Online Shops";

const ALL_LGS_OPTIONS = [
  "5 Mana",
  AGORA_STORE_NAME,
  "Arcane Sanctum",
  "Card Affinity",
  "Cards & Collections",
  "Cards Central",
  "Cards Citadel",
  "Dueller's Point",
  "Flagship Games",
  "Fyendal Hobby",
  "Games Haven",
  "Grey Ogre Games",
  "Hideout",
  "Hideyoshi",
  "Mana Pro",
  "Mox & Lotus",
  "MTG Asia",
  "OneMtg",
  "Sanctuary TCG",
  "Tefuda",
  "The TCG Marketplace",
];

export const LGS_OPTIONS = AGORA_SEARCH_ENABLED
  ? ALL_LGS_OPTIONS
  : ALL_LGS_OPTIONS.filter((store) => store !== AGORA_STORE_NAME);

export const SITE_TAGLINE =
  "Magic: The Gathering price checker for Singapore's LGS and online shops";

// Seasonal/promotional header logo. Default: img/gishath-fetch-web.png
export const SITE_LOGO_SRC = "img/gishath-fetch-web.png";
// Header display width (px). Default web logo: 120. Taller seasonal art (e.g. hats) often reads small at 120.
export const SITE_LOGO_WIDTH_PX = 120;

// Keep in sync with meta/og descriptions in frontend/index.html.
export const SITE_DESCRIPTION = `Compare MTG singles prices across ${LGS_OPTIONS.length} Singapore local game stores and online shops in one search. In-stock results sorted by price.`;

export const LGS_MAP = [
  {
    id: "5-mana-map",
    name: "5 Mana",
    address: "511 Guillemard Rd, #02-06, Singapore 399849",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.7686522542544!2d103.88875987494157!3d1.314306298673231!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da19ef83dc5edf%3A0xf45523d5c3efb509!2s5-MANA.SG!5e0!3m2!1sen!2ssg!4v1768142747318!5m2!1sen!2ssg",
    website: "https://5-mana.sg/",
  },
  {
    id: "agora-map",
    name: "Agora Hobby",
    address: "French Rd, #05-164 Blk 809, Singapore 200809",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.778050505021!2d103.85967687451628!3d1.3084089617085968!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da19c9f7d7f74d%3A0xeaa1a66df7d4bcd6!2sAgora%20Hobby!5e0!3m2!1sen!2ssg!4v1702820213937!5m2!1sen!2ssg",
    website: "https://agorahobby.com/",
  },
  {
    id: "arcane-sanctum-map",
    name: "Arcane Sanctum",
    address: "809 French Rd, #02-36 Kitchener Complex, Singapore 200809",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.778050505021!2d103.85967687451628!3d1.3084036!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da197e8c761a49%3A0x8c56b7150064528b!2sArcane%20Sanctum!5e0!3m2!1sen!2ssg!4v1785400000000!5m2!1sen!2ssg",
    website: "https://arcanesanctumtcg.com/",
  },
  {
    id: "cards-central-map",
    name: "Cards Central",
    address: "62A Smith Street, Chinatown, Singapore 058964",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.8188188188!2d103.844359!3d1.282578!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da190d6e6a1d4d%3A0x6e6e6e6e6e6e6e6e!2s62A%20Smith%20St%2C%20Singapore%20058964!5e0!3m2!1sen!2ssg!4v1731824736033!5m2!1sen!2ssg",
    website: "https://cardscentral.com/",
  },
  {
    id: "cards-citadel-map",
    name: "Cards Citadel",
    address: "Blk 10 North Bridge Road, #02-5117, Singapore 190010",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.783678524258!2d103.863559!3d1.305557!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da190c9e183751%3A0xa2119a95d1e683f2!2sCards%20Citadel!5e0!3m2!1sen!2ssg!4v1782086400000!5m2!1sen!2ssg",
    website: "https://cardscitadel.com/",
  },
  {
    id: "dueller-point-map",
    name: "Dueller's Point",
    address: "450 Hougang Ave 10, B1-541, Singapore 530450",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.6621597567673!2d103.89300967489284!3d1.3793695614804176!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da163eecb250ff%3A0xc7c259e72671dc62!2sDueller's%20Point!5e0!3m2!1sen!2ssg!4v1771347706226!5m2!1sen!2ssg",
    website: "https://www.duellerspoint.com/",
  },
  {
    id: "flagship-games-map",
    name: "Flagship Games",
    address: "214 Bishan St. 23, B1-223, Singapore 570214",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d490.0218996351789!2d103.84829838647084!3d1.3574649065942905!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da173ef6ffcc0b%3A0x880386dee363a253!2sFlagship%20Games!5e0!3m2!1sen!2ssg!4v1734958555684!5m2!1sen!2ssg",
    website: "https://www.flagshipgames.sg/",
  },
  {
    id: "fyendal-hobby-map",
    name: "Fyendal Hobby",
    address: "86 Marine Parade Central, #04-305, Singapore 440086",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.79!2d103.9067387!3d1.3017381!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da19a72dacf6d1%3A0x5ff49c2fc4a11159!2sFyendal%20Hobby!5e0!3m2!1sen!2ssg!4v1782000000000!5m2!1sen!2ssg",
    website: "https://fyendalhobby.com/",
  },
  {
    id: "games-haven-pl-map",
    name: "Games Haven - Paya Lebar",
    address: "736 Geylang Rd, Singapore 389647",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d63819.358332241325!2d103.79905633083244!3d1.350592080054757!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da1817d10ac901%3A0x2cacb3a0679089a2!2sGames%20Haven!5e0!3m2!1sen!2ssg!4v1702821045126!5m2!1sen!2ssg",
    website: "https://www.gameshaventcg.com/",
  },
  {
    id: "grey-ogre-map",
    name: "Grey Ogre Games",
    address: "83 Club St, Singapore 069451",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.8199964760065!2d103.84085797576442!3d1.2817574584814586!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da190d242b70db%3A0x965b932c3bc19eda!2sGrey%20Ogre%20Games!5e0!3m2!1sen!2ssg!4v1702821297360!5m2!1sen!2ssg",
    website: "https://www.greyogregames.com/",
  },
  {
    id: "hideyoshi-map",
    name: "Hideyoshi",
    address:
      "504 Jurong West Street 51, #04-211, Hong Kah Court, Singapore 640504",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d63838.71666448266!2d103.7192003!3d1.3492252!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da0f00180a50f3%3A0xedf0967d08ff8944!2sHideyoshi!5e0!3m2!1sen!2ssg!4v1782000000000!5m2!1sen!2ssg",
    website: "https://hideyoshitcg.com/",
  },
  {
    id: "hideout-map",
    name: "Hideout",
    address: "803 King George's Ave, #02-190, Singapore 200803",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d15955.112777358516!2d103.84179288715819!3d1.3083185!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da19e075f4c4f5%3A0x60e4a2c61816be63!2sHideout!5e0!3m2!1sen!2ssg!4v1702821327690!5m2!1sen!2ssg",
    website: "https://hideoutcg.com/",
  },
  {
    id: "manapro-map",
    name: "Mana Pro",
    address: "BLK 203 Choa Chu Kang Ave 1, B1-41, Singapore 680203",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.6584888121897!2d103.74693327451605!3d1.3815577614740542!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da1176665e2737%3A0x3b8608ab4d67724f!2sMana%20Pro!5e0!3m2!1sen!2ssg!4v1702821359528!5m2!1sen!2ssg",
    website: "https://sg-manapro.com/",
  },
  {
    id: "mox-map",
    name: "Mox & Lotus",
    address: "215 Bedok North Street 1, #02-85, Singapore 460215",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m14!1m8!1m3!1d15954.999958678827!2d103.9334704!3d1.3259392!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da19d89d198d6b%3A0xb3e238feedd6c90d!2sMox%20%26%20Lotus!5e0!3m2!1sen!2ssg!4v1730797737444!5m2!1sen!2ssg",
    website: "https://www.moxandlotus.sg/",
  },
  {
    id: "mtg-asia-map",
    name: "MTG Asia",
    address: "261 Waterloo St, #03-28, Singapore 180261",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.7930896678654!2d103.8493947744998!3d1.2989162986887468!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da19bb4a2bee83%3A0x28725aa3a3e2a51!2sMTG-Asia!5e0!3m2!1sen!2ssg!4v1703085334392!5m2!1sen!2ssg",
    website: "https://mtg-asia.com/",
  },
  {
    id: "sanctuary-tcg-map",
    name: "Sanctuary TCG",
    address: "464 Crawford Ln, #02-01, Singapore 190464",
    mapsUrl: "https://maps.app.goo.gl/J7dKvRZ79repmAi66",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.788376!2d103.8508933!3d1.3027535!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da1923330eaeb7%3A0x9c5f033683280c1b!2sSanctuary%20TCG!5e0!3m2!1sen!2ssg!4v1766166134000!5m2!1sen!2ssg",
    website: "https://sanctuarytcg.online/",
  },
  {
    id: "onemtg-map",
    name: "One MTG",
    address: "100 Jln Sultan, #03-11 Sultan Plaza, Singapore 199001",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.7866900551694!2d103.85910407451628!3d1.3029641617257042!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da19180d91f3a1%3A0x75c807bf93d430a4!2sOne%20MTG!5e0!3m2!1sen!2ssg!4v1702821425238!5m2!1sen!2ssg",
    website: "https://onemtg.com.sg/",
  },
  {
    id: "tefuda-map",
    name: "Tefuda",
    address: "401 MacPherson Rd, #B1-02 Macpherson Mall, Singapore 368125",
    iframe:
      "https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3988.740634996764!2d103.8765490749657!3d1.3317319986556433!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x31da178ea031acdb%3A0xac7ea94397d6a870!2sTefuda!5e0!3m2!1sen!2ssg!4v1743179304416!5m2!1sen!2ssg",
    website: "https://tefudagames.com/",
  },
];

export const MIN_SEARCH_LENGTH = 3;
// Covers the longest MTG card name (~141 characters) with a small buffer while
// rejecting bot paragraph spam.
export const MAX_SEARCH_LENGTH = 150;

const DEFAULT_API_BASE_URL = "https://api.gishathfetch.com";

function resolveApiBaseUrl() {
  const raw = import.meta.env.VITE_API_BASE_URL;
  if (raw === "") {
    return "";
  }
  if (typeof raw === "string" && raw.trim() !== "") {
    return raw.trim().replace(/\/$/, "");
  }
  return DEFAULT_API_BASE_URL;
}

export const API_BASE_URL = resolveApiBaseUrl();

function apiUrl(path) {
  return API_BASE_URL ? `${API_BASE_URL}${path}` : path;
}

export const API_SEARCH_URL = apiUrl("/search");

/** API host endpoint that mints the HttpOnly search session cookie. */
export const API_SESSION_URL = apiUrl("/session");

/** Cloudflare Turnstile site key for session minting (empty = disabled in dev). */
export const TURNSTILE_SITE_KEY =
  typeof import.meta.env.VITE_TURNSTILE_SITE_KEY === "string"
    ? import.meta.env.VITE_TURNSTILE_SITE_KEY.trim()
    : "";

/** Query param sent with GET /session when Turnstile is enabled. */
export const TURNSTILE_TOKEN_QUERY_PARAM = "turnstileToken";

/** Query param for GET /session that returns notice/maintenance without Turnstile. */
export const STATUS_ONLY_QUERY_PARAM = "statusOnly";

export const BASE_URL = "https://gishathfetch.com/";

/** Deep link that opens the main privacy policy modal on the site. */
export const PRIVACY_POLICY_URL = `${BASE_URL}?privacy=1`;

export const TELEGRAM_BOT_HANDLE_URL = "https://t.me/GishathFetchBot";

/** Static page on gishathfetch.com (deployed from frontend/public/). */
export const TELEGRAM_BOT_PRIVACY_URL = `${BASE_URL}telegram-bot-privacy.html`;

// Same-origin on production (served from gishathfetch.com via CloudFront).
export const TOP_SEARCH_KEYWORDS_URL =
  "/analytics/top-search-keywords/latest.json";

// Same-origin on production (served from gishathfetch.com via CloudFront).
export const CK_PRICE_CHANGES_URL = "/analytics/ck-price-changes/latest.json";

export const TOP_SEARCH_KEYWORDS_DISPLAY_LIMIT = 20;
export const CK_PRICE_CHANGES_DISPLAY_LIMIT = 20;
export const TOP_SEARCH_KEYWORDS_MOBILE_DISPLAY_LIMIT = 10;
export const DESKTOP_MIN_WIDTH_MEDIA_QUERY = "(min-width: 768px)";

// UTM params for popular search pill links (GA4 session attribution).
export const POPULAR_SEARCH_UTM_SOURCE = "popular_searches";
export const POPULAR_SEARCH_UTM_MEDIUM = "internal";
export const POPULAR_SEARCH_UTM_CAMPAIGN = "popular_searches";

// Google AdSense — use a separate ad unit per placement.
export const ADSENSE_CLIENT = "ca-pub-2393161407259792";
export const ADSENSE_DISPLAY_AD_SLOT = "6707964257";
export const ADSENSE_IN_FEED_AD_SLOT = "7667010672";
export const ADSENSE_IN_FEED_LAYOUT_KEY = "-6t+ed+2i-1n-4w";
