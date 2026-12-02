package catalog

import (
	"github.com/foomo/schaumamoi/pkg/internal/mock/taste"
	"github.com/foomo/schaumamoi/pkg/personalization"
)

// HomeDecoration is the home department: 24 cushions, 24 lamps, 24 vases. Their
// attractors use the shared style dimensions and the home-only ones, never the
// fashion-only ones, so each persona's fashion taste ranks them only by what carries over.
func HomeDecoration() []Item {
	return []Item{
		homeItem(CategoryCushions, "HOME_01", "Boudoir Velvet Cushion", "plum", 69,
			"Plum velvet with gold tassels — plush, romantic and a little theatrical.",
			personalization.Vector{
				taste.Opulent: 0.85, taste.Romantic: 0.7, taste.Colourful: 0.6,
				taste.Classic: 0.3, taste.Cozy: 0.5, taste.Minimalistic: -0.6,
			}),
		homeItem(CategoryCushions, "HOME_02", "Fireside Knit Cushion", "cream", 49,
			"Cream cable knit, soft and heavy — traditional comfort for the armchair.",
			personalization.Vector{
				taste.Cozy: 0.9, taste.Classic: 0.7, taste.Natural: 0.4, taste.Retro: 0.3,
			}),
		homeItem(CategoryCushions, "HOME_03", "Driftwood Linen Cushion", "sand", 39,
			"Sand washed linen, no trim at all — plain, natural and easy.",
			personalization.Vector{
				taste.Natural: 0.85, taste.Minimalistic: 0.75, taste.Bohemian: 0.4, taste.Cozy: 0.3,
			}),
		homeItem(CategoryCushions, "HOME_04", "Zigzag Print Cushion", "mustard", 45,
			"Mustard and black geometric print — graphic, bold, a nod to the seventies.",
			personalization.Vector{
				taste.Modern: 0.6, taste.Bold: 0.8, taste.Colourful: 0.7, taste.Retro: 0.6,
				taste.Edgy: 0.3,
			}),
		homeItem(CategoryLamps, "HOME_05", "Archive Brass Table Lamp", "gold", 189,
			"Polished brass with a pleated shade — classic, warm library light.",
			personalization.Vector{
				taste.Classic: 0.9, taste.Opulent: 0.4, taste.Retro: 0.4, taste.Cozy: 0.5,
				taste.Modern: -0.5,
			}),
		homeItem(CategoryLamps, "HOME_06", "Halden Concrete Pendant", "grey", 159,
			"Raw concrete pendant on a black cord — industrial, severe and modern.",
			personalization.Vector{
				taste.Industrial: 0.9, taste.Modern: 0.85, taste.Minimalistic: 0.75, taste.Edgy: 0.6,
				taste.Classic: -0.4,
			}),
		homeItem(CategoryLamps, "HOME_07", "Bali Rattan Floor Lamp", "sand", 129,
			"Woven rattan shade on a tall stand — natural, bohemian, soft evening light.",
			personalization.Vector{
				taste.Natural: 0.9, taste.Bohemian: 0.85, taste.Cozy: 0.4,
			}),
		homeItem(CategoryLamps, "HOME_08", "Versailles Crystal Lamp", "champagne", 249,
			"Cut crystal base under a silk shade — glamorous, romantic, made to sparkle.",
			personalization.Vector{
				taste.Opulent: 0.95, taste.Romantic: 0.75, taste.Bold: 0.5, taste.Classic: 0.4,
				taste.Minimalistic: -0.7,
			}),
		homeItem(CategoryVases, "HOME_09", "Kiln Stoneware Vase", "sand", 59,
			"Hand-thrown stoneware with a raw foot — natural, quiet and minimal.",
			personalization.Vector{
				taste.Natural: 0.85, taste.Minimalistic: 0.7, taste.Cozy: 0.2, taste.Modern: 0.2,
			}),
		homeItem(CategoryVases, "HOME_10", "Obsidian Glass Vase", "black", 79,
			"Smoked black glass cylinder — sharp, modern, with an industrial edge.",
			personalization.Vector{
				taste.Modern: 0.85, taste.Minimalistic: 0.8, taste.Edgy: 0.6, taste.Industrial: 0.4,
			}),
		homeItem(CategoryVases, "HOME_11", "Canton Ginger Jar", "navy", 99,
			"Blue and white porcelain with a lid — classic, traditional, a little old-fashioned.",
			personalization.Vector{
				taste.Classic: 0.95, taste.Retro: 0.5, taste.Colourful: 0.3, taste.Modern: -0.6,
			}),
		homeItem(CategoryVases, "HOME_12", "Carnevale Murano Vase", "rose", 149,
			"Swirled Murano glass in rose and amber — loud, colourful and ornate.",
			personalization.Vector{
				taste.Colourful: 0.9, taste.Bold: 0.8, taste.Opulent: 0.6, taste.Retro: 0.4,
				taste.Minimalistic: -0.5,
			}),
		homeItem(CategoryCushions, "HOME_13", "Cloud Bouclé Cushion", "cream", 59,
			"Cream bouclé, nubby and soft — cozy, and quietly modern.",
			personalization.Vector{
				taste.Cozy: 0.85, taste.Minimalistic: 0.5, taste.Modern: 0.4, taste.Natural: 0.3,
			}),
		homeItem(CategoryCushions, "HOME_14", "Posy Embroidered Cushion", "rose", 55,
			"Rose cotton with embroidered floral sprays — romantic and a little retro.",
			personalization.Vector{
				taste.Romantic: 0.7, taste.Retro: 0.6, taste.Colourful: 0.6, taste.Classic: 0.4,
				taste.Cozy: 0.4,
			}),
		homeItem(CategoryLamps, "HOME_15", "Meridian Arc Floor Lamp", "black", 229,
			"Black steel arc floor lamp with a dome shade — modern, graphic, a little industrial.",
			personalization.Vector{
				taste.Modern: 0.85, taste.Industrial: 0.6, taste.Minimalistic: 0.6, taste.Edgy: 0.4,
				taste.Bold: 0.3,
			}),
		homeItem(CategoryLamps, "HOME_16", "Grove Ceramic Table Lamp", "olive", 139,
			"Olive glazed ceramic base under a linen shade — natural, calm and homely.",
			personalization.Vector{
				taste.Natural: 0.7, taste.Cozy: 0.6, taste.Classic: 0.3, taste.Minimalistic: 0.3,
			}),
		homeItem(CategoryVases, "HOME_17", "Coupe Fluted Vase", "champagne", 89,
			"Champagne fluted glass — elegant and romantic, it catches the light.",
			personalization.Vector{
				taste.Romantic: 0.6, taste.Opulent: 0.6, taste.Classic: 0.5,
			}),
		homeItem(CategoryVases, "HOME_18", "Sienna Terracotta Vase", "terracotta", 49,
			"Earthy terracotta with a raw foot — rustic, natural and bohemian.",
			personalization.Vector{
				taste.Natural: 0.8, taste.Bohemian: 0.7, taste.Cozy: 0.4, taste.Retro: 0.2,
			}),
		homeItem(CategoryCushions, "HOME_19", "Heirloom Tapestry Cushion", "burgundy", 79,
			"Burgundy tapestry with a floral border and tassels — classic, warm and a little old-world, never modern.",
			personalization.Vector{
				taste.Classic: 0.8, taste.Cozy: 0.6, taste.Retro: 0.4, taste.Romantic: 0.3,
				taste.Modern: -0.4,
			}),
		homeItem(CategoryCushions, "HOME_20", "Gilded Damask Cushion", "gold", 129,
			"Gold silk damask with heavy tassels — opulent, bold and made to be noticed, the opposite of minimal.",
			personalization.Vector{
				taste.Opulent: 0.9, taste.Bold: 0.6, taste.Classic: 0.3, taste.Minimalistic: -0.5,
			}),
		homeItem(CategoryCushions, "HOME_21", "Peony Silk Cushion", "blush", 75,
			"Blush silk with a painted floral spray — soft, romantic and quietly lavish.",
			personalization.Vector{
				taste.Romantic: 0.85, taste.Opulent: 0.5, taste.Colourful: 0.4, taste.Cozy: 0.3,
			}),
		homeItem(CategoryCushions, "HOME_22", "Fuchsia Fringe Cushion", "fuchsia", 59,
			"Fuchsia velvet with a tassel fringe — loud, colourful, a little bohemian and anything but minimal.",
			personalization.Vector{
				taste.Colourful: 0.9, taste.Bold: 0.8, taste.Bohemian: 0.4, taste.Minimalistic: -0.6,
			}),
		homeItem(CategoryCushions, "HOME_23", "Ash Linen Cushion", "stone", 35,
			"Stone linen, flat and unadorned — minimal, natural and modern, nothing but texture.",
			personalization.Vector{
				taste.Minimalistic: 0.85, taste.Natural: 0.6, taste.Modern: 0.5,
			}),
		homeItem(CategoryCushions, "HOME_24", "Kilim Weave Cushion", "rust", 65,
			"Rust kilim in a geometric weave with tassels — bohemian, earthy, colourful and a little retro.",
			personalization.Vector{
				taste.Bohemian: 0.9, taste.Natural: 0.5, taste.Colourful: 0.5, taste.Retro: 0.3,
			}),
		homeItem(CategoryCushions, "HOME_25", "Graphite Knit Cushion", "charcoal", 49,
			"Charcoal chunky knit, plain and dense — cozy and modern, minimal with a severe edge.",
			personalization.Vector{
				taste.Cozy: 0.7, taste.Modern: 0.6, taste.Minimalistic: 0.5, taste.Edgy: 0.3,
			}),
		homeItem(CategoryCushions, "HOME_26", "Mod Circle Cushion", "teal", 45,
			"Teal and mustard geometric circles — retro, colourful and bold, straight out of the sixties.",
			personalization.Vector{
				taste.Retro: 0.85, taste.Colourful: 0.7, taste.Bold: 0.5, taste.Modern: 0.2,
			}),
		homeItem(CategoryCushions, "HOME_27", "Moss Bouclé Cushion", "sage", 65,
			"Sage bouclé, soft and nubby — natural, cozy, calm and a touch bohemian.",
			personalization.Vector{
				taste.Cozy: 0.8, taste.Natural: 0.7, taste.Bohemian: 0.3, taste.Minimalistic: 0.2,
			}),
		homeItem(CategoryCushions, "HOME_28", "Noir Velvet Cushion", "black", 59,
			"Black velvet, plain and glossy — moody and edgy, a little decadent, a little modern.",
			personalization.Vector{
				taste.Edgy: 0.7, taste.Opulent: 0.5, taste.Modern: 0.4, taste.Bold: 0.4,
				taste.Cozy: 0.2,
			}),
		homeItem(CategoryCushions, "HOME_29", "Cottage Check Cushion", "sky", 39,
			"Sky blue cotton check with a ditsy floral border — homely, retro and classic.",
			personalization.Vector{
				taste.Retro: 0.6, taste.Cozy: 0.6, taste.Classic: 0.5, taste.Romantic: 0.3,
			}),
		homeItem(CategoryCushions, "HOME_30", "Marrakesh Tassel Cushion", "terracotta", 55,
			"Terracotta linen with tassels at each corner — natural, bohemian, warm and a little colourful.",
			personalization.Vector{
				taste.Bohemian: 0.8, taste.Natural: 0.7, taste.Cozy: 0.3, taste.Colourful: 0.3,
			}),
		homeItem(CategoryCushions, "HOME_31", "Monochrome Grid Cushion", "white", 42,
			"White and black geometric grid — graphic, modern and crisp, minimal but bold, with an edge.",
			personalization.Vector{
				taste.Modern: 0.8, taste.Minimalistic: 0.5, taste.Bold: 0.5, taste.Edgy: 0.4,
			}),
		homeItem(CategoryCushions, "HOME_32", "Petal Bouclé Cushion", "peach", 62,
			"Peach bouclé, round and plump — cozy, romantic and sweet, softly colourful.",
			personalization.Vector{
				taste.Cozy: 0.7, taste.Romantic: 0.6, taste.Colourful: 0.3, taste.Modern: 0.2,
			}),
		homeItem(CategoryCushions, "HOME_33", "Regency Piped Cushion", "navy", 72,
			"Navy linen with an ivory piped edge — classic and tailored, a country-house staple, not modern at all.",
			personalization.Vector{
				taste.Classic: 0.9, taste.Cozy: 0.3, taste.Minimalistic: 0.2, taste.Modern: -0.4,
			}),
		homeItem(CategoryCushions, "HOME_34", "Jaipur Mirrorwork Cushion", "emerald", 119,
			"Emerald cotton with mirrorwork and floral embroidery — colourful, bohemian, rich and bold.",
			personalization.Vector{
				taste.Colourful: 0.8, taste.Bohemian: 0.7, taste.Opulent: 0.4, taste.Bold: 0.4,
			}),
		homeItem(CategoryCushions, "HOME_35", "Everyday Cotton Cushion", "taupe", 29,
			"Taupe cotton, simple and soft — an easy, unassuming cushion for every sofa.",
			personalization.Vector{
				taste.Cozy: 0.5, taste.Minimalistic: 0.3, taste.Classic: 0.2, taste.Natural: 0.2,
			}),
		homeItem(CategoryCushions, "HOME_36", "Lilac Ruffle Cushion", "lilac", 52,
			"Lilac cotton with a ruffled edge — romantic, bohemian and a little whimsical, nothing modern about it.",
			personalization.Vector{
				taste.Romantic: 0.8, taste.Bohemian: 0.5, taste.Colourful: 0.4, taste.Modern: -0.3,
			}),
		homeItem(CategoryLamps, "HOME_37", "Foundry Cage Pendant", "black", 119,
			"Black steel cage pendant with a bare bulb — industrial and edgy, workshop-raw, modern and spare.",
			personalization.Vector{
				taste.Industrial: 0.9, taste.Edgy: 0.7, taste.Modern: 0.4, taste.Minimalistic: 0.3,
			}),
		homeItem(CategoryLamps, "HOME_38", "Workshop Enamel Pendant", "red", 79,
			"Red enamel dome pendant — industrial, retro and bold, a factory light gone cheerful.",
			personalization.Vector{
				taste.Industrial: 0.7, taste.Retro: 0.6, taste.Bold: 0.6, taste.Classic: 0.2,
			}),
		homeItem(CategoryLamps, "HOME_39", "Lantern Stained-Glass Lamp", "ochre", 189,
			"Ochre stained-glass shade on a bronze base — retro, colourful, classic and warm, warmly old-fashioned.",
			personalization.Vector{
				taste.Retro: 0.8, taste.Colourful: 0.6, taste.Classic: 0.5, taste.Cozy: 0.4,
				taste.Modern: -0.4,
			}),
		homeItem(CategoryLamps, "HOME_40", "Belle Époque Crystal Lamp", "silver", 299,
			"Silver and cut crystal under a pleated silk shade — opulent, romantic, classic grand-hotel glamour.",
			personalization.Vector{
				taste.Opulent: 0.85, taste.Romantic: 0.6, taste.Classic: 0.6, taste.Minimalistic: -0.5,
			}),
		homeItem(CategoryLamps, "HOME_41", "Nordic Oak Floor Lamp", "camel", 179,
			"Oak tripod floor lamp with a linen shade — natural, modern and minimal, Scandinavian calm.",
			personalization.Vector{
				taste.Natural: 0.7, taste.Modern: 0.6, taste.Minimalistic: 0.6, taste.Cozy: 0.3,
			}),
		homeItem(CategoryLamps, "HOME_42", "Seagrass Woven Pendant", "khaki", 99,
			"Woven seagrass pendant — natural and bohemian, a cozy light falling through the weave.",
			personalization.Vector{
				taste.Natural: 0.8, taste.Bohemian: 0.7, taste.Cozy: 0.3,
			}),
		homeItem(CategoryLamps, "HOME_43", "Chatelaine Pleated Table Lamp", "ivory", 149,
			"Ivory pleated shade on a turned base — classic and cozy, made for the side table, a little romantic, never modern.",
			personalization.Vector{
				taste.Classic: 0.85, taste.Cozy: 0.6, taste.Romantic: 0.2, taste.Modern: -0.4,
			}),
		homeItem(CategoryLamps, "HOME_44", "Burnished Copper Pendant", "copper", 139,
			"Burnished copper dome pendant — industrial but warm, cozy, a little retro, a little modern.",
			personalization.Vector{
				taste.Industrial: 0.7, taste.Retro: 0.4, taste.Cozy: 0.4, taste.Modern: 0.3,
			}),
		homeItem(CategoryLamps, "HOME_45", "Mono Tube Floor Lamp", "white", 249,
			"White steel tube floor lamp, a single line of light — minimal and modern, gallery-clean with a slight edge.",
			personalization.Vector{
				taste.Minimalistic: 0.9, taste.Modern: 0.8, taste.Edgy: 0.2,
			}),
		homeItem(CategoryLamps, "HOME_46", "Bloom Mushroom Table Lamp", "peach", 109,
			"Peach glass mushroom lamp — retro, playful, softly colourful and cozy.",
			personalization.Vector{
				taste.Retro: 0.8, taste.Colourful: 0.5, taste.Cozy: 0.4, taste.Modern: 0.3,
			}),
		homeItem(CategoryLamps, "HOME_47", "Gilded Palm Floor Lamp", "gold", 499,
			"Gold brass palm-leaf floor lamp — opulent and bold, unashamed retro Hollywood glamour, anything but minimal.",
			personalization.Vector{
				taste.Opulent: 0.9, taste.Bold: 0.8, taste.Retro: 0.4, taste.Minimalistic: -0.7,
			}),
		homeItem(CategoryLamps, "HOME_48", "Werkbank Task Lamp", "charcoal", 89,
			"Charcoal steel task lamp on a concrete base — industrial, functional, modern and minimal, nothing classic.",
			personalization.Vector{
				taste.Industrial: 0.8, taste.Modern: 0.6, taste.Minimalistic: 0.4, taste.Classic: -0.3,
			}),
		homeItem(CategoryLamps, "HOME_49", "Kasbah Pierced Lantern Lamp", "bronze", 159,
			"Pierced bronze lantern lamp throwing patterned shadows — bohemian, opulent and cozy.",
			personalization.Vector{
				taste.Bohemian: 0.8, taste.Opulent: 0.5, taste.Cozy: 0.4, taste.Colourful: 0.2,
			}),
		homeItem(CategoryLamps, "HOME_50", "Rosé Fringe Table Lamp", "blush", 129,
			"Blush silk shade with a beaded fringe — romantic, opulent, a little retro and colourful, made for a boudoir.",
			personalization.Vector{
				taste.Romantic: 0.85, taste.Opulent: 0.5, taste.Retro: 0.3, taste.Colourful: 0.3,
			}),
		homeItem(CategoryLamps, "HOME_51", "Brutal Concrete Floor Lamp", "stone", 329,
			"Raw concrete floor lamp — industrial, minimal and modern, severe with an edge.",
			personalization.Vector{
				taste.Industrial: 0.8, taste.Minimalistic: 0.7, taste.Modern: 0.5, taste.Edgy: 0.4,
			}),
		homeItem(CategoryLamps, "HOME_52", "Reading Room Banker's Lamp", "emerald", 115,
			"Emerald glass banker's lamp on a brass stem — classic, retro, the reading room at home, cozy and not modern.",
			personalization.Vector{
				taste.Classic: 0.8, taste.Retro: 0.7, taste.Cozy: 0.3, taste.Modern: -0.3,
			}),
		homeItem(CategoryLamps, "HOME_53", "Lantern Paper Pendant", "ivory", 69,
			"Ivory paper pendant — soft, natural, cozy and quietly modern and minimal.",
			personalization.Vector{
				taste.Natural: 0.6, taste.Modern: 0.4, taste.Minimalistic: 0.4, taste.Cozy: 0.4,
			}),
		homeItem(CategoryLamps, "HOME_54", "Simple Ceramic Bedside Lamp", "taupe", 59,
			"Taupe ceramic base with a plain shade — a modest, cozy bedside light.",
			personalization.Vector{
				taste.Cozy: 0.5, taste.Classic: 0.2, taste.Minimalistic: 0.2,
			}),
		homeItem(CategoryVases, "HOME_55", "Plinth Porcelain Vase", "white", 45,
			"White matte porcelain cylinder — minimal and modern, nothing to distract from the stems.",
			personalization.Vector{
				taste.Minimalistic: 0.9, taste.Modern: 0.7, taste.Natural: 0.2,
			}),
		homeItem(CategoryVases, "HOME_56", "Fjord Stoneware Vase", "sage", 69,
			"Sage stoneware with a raw foot and speckled glaze — natural, calm, minimal and handmade.",
			personalization.Vector{
				taste.Natural: 0.85, taste.Minimalistic: 0.4, taste.Cozy: 0.3, taste.Bohemian: 0.3,
			}),
		homeItem(CategoryVases, "HOME_57", "Delft Tulip Vase", "cobalt", 89,
			"Blue and white painted earthenware — classic, retro, Dutch-kitchen traditional, a little colourful.",
			personalization.Vector{
				taste.Classic: 0.8, taste.Retro: 0.6, taste.Cozy: 0.3, taste.Colourful: 0.3,
			}),
		homeItem(CategoryVases, "HOME_58", "Venetian Gold Swirl Vase", "ruby", 189,
			"Ruby glass with a gold swirl — opulent, bold, colourful and romantic, a jewel on the sideboard.",
			personalization.Vector{
				taste.Opulent: 0.85, taste.Bold: 0.7, taste.Colourful: 0.6, taste.Romantic: 0.4,
				taste.Minimalistic: -0.5,
			}),
		homeItem(CategoryVases, "HOME_59", "Bourbon Smoked Glass Vase", "chocolate", 65,
			"Smoked chocolate glass, curvy and dark — retro, warm, moody and a little bold.",
			personalization.Vector{
				taste.Retro: 0.7, taste.Cozy: 0.4, taste.Edgy: 0.3, taste.Bold: 0.3,
			}),
		homeItem(CategoryVases, "HOME_60", "Forge Iron Vase", "charcoal", 75,
			"Blackened iron cylinder with rivets — industrial and edgy, an old-workshop look.",
			personalization.Vector{
				taste.Industrial: 0.8, taste.Edgy: 0.7, taste.Retro: 0.3,
			}),
		homeItem(CategoryVases, "HOME_61", "Olive Grove Stoneware Jar", "olive", 119,
			"Olive-glazed stoneware jar, wide and heavy — rustic, natural, cozy and classic.",
			personalization.Vector{
				taste.Natural: 0.7, taste.Cozy: 0.4, taste.Classic: 0.3, taste.Bohemian: 0.3,
			}),
		homeItem(CategoryVases, "HOME_62", "Colour Block Ceramic Vase", "coral", 55,
			"Coral and teal colour-blocked ceramic — bright, colourful, cheerfully bold and modern.",
			personalization.Vector{
				taste.Colourful: 0.9, taste.Bold: 0.6, taste.Modern: 0.4, taste.Bohemian: 0.2,
			}),
		homeItem(CategoryVases, "HOME_63", "Amour Scalloped Vase", "blush", 79,
			"Blush glass with a scalloped rim — romantic, delicate, classic, a little lavish.",
			personalization.Vector{
				taste.Romantic: 0.85, taste.Classic: 0.3, taste.Colourful: 0.3, taste.Opulent: 0.3,
			}),
		homeItem(CategoryVases, "HOME_64", "Monolith Concrete Vase", "grey", 49,
			"Cast concrete cylinder with sharp edges — industrial, minimal, modern and brutalist.",
			personalization.Vector{
				taste.Industrial: 0.8, taste.Minimalistic: 0.7, taste.Modern: 0.6, taste.Edgy: 0.4,
			}),
		homeItem(CategoryVases, "HOME_65", "Imperial Lidded Jar", "sapphire", 299,
			"Sapphire porcelain jar with a lid, gilded at the rim — classic and opulent, a bold museum piece, not modern at all.",
			personalization.Vector{
				taste.Classic: 0.8, taste.Opulent: 0.7, taste.Bold: 0.4, taste.Modern: -0.5,
			}),
		homeItem(CategoryVases, "HOME_66", "Disco Swirl Vase", "mustard", 59,
			"Mustard and orange swirl glass — retro, bold and colourful, seventies to the core.",
			personalization.Vector{
				taste.Retro: 0.9, taste.Bold: 0.6, taste.Colourful: 0.6,
			}),
		homeItem(CategoryVases, "HOME_67", "Wabi Rust Stoneware Vase", "rust", 85,
			"Rust-glazed stoneware, lopsided and imperfect — bohemian, natural, a little colourful and wild.",
			personalization.Vector{
				taste.Bohemian: 0.8, taste.Natural: 0.6, taste.Colourful: 0.3, taste.Edgy: 0.2,
			}),
		homeItem(CategoryVases, "HOME_68", "Deco Emerald Vase", "emerald", 139,
			"Emerald glass with a stepped deco profile — glamorous, retro and bold, a little classic.",
			personalization.Vector{
				taste.Opulent: 0.6, taste.Retro: 0.6, taste.Bold: 0.6, taste.Classic: 0.3,
			}),
		homeItem(CategoryVases, "HOME_69", "Plain Glass Bud Vase", "silver", 25,
			"Simple silver-grey glass bud vase — modest and modern, it suits any shelf.",
			personalization.Vector{
				taste.Modern: 0.4, taste.Minimalistic: 0.4, taste.Classic: 0.2,
			}),
		homeItem(CategoryVases, "HOME_70", "Nightfall Smoked Jar", "indigo", 85,
			"Smoked indigo glass jar — modern and moody, minimal with a quiet edge and a little bold.",
			personalization.Vector{
				taste.Modern: 0.6, taste.Edgy: 0.5, taste.Minimalistic: 0.4, taste.Bold: 0.3,
			}),
		homeItem(CategoryVases, "HOME_71", "Lavande Ceramic Vase", "lilac", 49,
			"Lilac ceramic, softly rounded — romantic, cozy, natural and country-classic.",
			personalization.Vector{
				taste.Romantic: 0.6, taste.Cozy: 0.5, taste.Natural: 0.4, taste.Classic: 0.3,
			}),
		homeItem(CategoryVases, "HOME_72", "Dune Stoneware Floor Vase", "ochre", 179,
			"Tall ochre stoneware floor vase — earthy and natural, bold, bohemian, a statement for an empty corner.",
			personalization.Vector{
				taste.Natural: 0.7, taste.Bold: 0.5, taste.Bohemian: 0.4, taste.Modern: 0.3,
			}),
	}
}
