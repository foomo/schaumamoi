package catalog

import (
	"github.com/foomo/schaumamoi/pkg/internal/mock/taste"
	"github.com/foomo/schaumamoi/pkg/personalization"
)

// HomeDecoration is the home department: four cushions, four lamps, four vases. Their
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
	}
}
