package catalog

import (
	"github.com/foomo/schaumamoi/pkg/internal/mock/taste"
	"github.com/foomo/schaumamoi/pkg/personalization"
)

// Dresses is the dress rail, four per occasion.
func Dresses() []Item {
	return []Item{
		dress("DRESS_01", "Whitehall Sheath Dress", OccasionBusiness, LengthMidi, "navy", 189,
			"Sharply tailored navy sheath, classic structured line — conservative boardroom wear, nothing modern about it.",
			personalization.Vector{
				taste.Business: 0.9, taste.Classic: 0.8, taste.Minimalistic: 0.5, taste.Feminine: 0.2,
				taste.Structured: 0.9, taste.Retro: 0.3,
			}),
		dress("DRESS_02", "Margot Shift Dress", OccasionBusiness, LengthMidi, "charcoal", 159,
			"Charcoal wool shift with a soft sixties line: understated, classic office wear.",
			personalization.Vector{
				taste.Business: 0.85, taste.Classic: 0.7, taste.Minimalistic: 0.6,
				taste.Structured: 0.6, taste.Retro: 0.5,
			}),
		dress("DRESS_03", "Monolith Column Dress", OccasionBusiness, LengthMaxi, "black", 229,
			"Severe black column, architectural seams and hard edges — contemporary business wear for a minimalist.",
			personalization.Vector{
				taste.Business: 0.7, taste.Modern: 0.9, taste.Minimalistic: 0.8,
				taste.Structured: 0.9, taste.Edgy: 0.8, taste.Bold: 0.5,
			}),
		dress("DRESS_04", "Laurel Wrap Dress", OccasionBusiness, LengthMidi, "burgundy", 139,
			"Fluid burgundy crepe wrap, seventies cut — softly feminine, the least formal of the business rail.",
			personalization.Vector{
				taste.Business: 0.6, taste.Classic: 0.5, taste.Feminine: 0.6,
				taste.Retro: 0.8, taste.Romantic: 0.4, taste.Bold: 0.4, taste.Structured: 0.2,
			}),
		dress("DRESS_05", "Starlet Sequin Dress", OccasionFestive, LengthMini, "gold", 249,
			"All-over gold sequins, short and loud — maximum party, the opposite of understated.",
			personalization.Vector{
				taste.Festive: 0.95, taste.Opulent: 0.9, taste.Feminine: 0.7, taste.Minimalistic: -0.8,
				taste.Bold: 0.9, taste.Colourful: 0.8,
			}),
		dress("DRESS_06", "Belvedere Velvet Gown", OccasionFestive, LengthMaxi, "emerald", 329,
			"Floor-length emerald velvet: rich, saturated, classic gala glamour.",
			personalization.Vector{
				taste.Festive: 0.9, taste.Opulent: 0.85, taste.Classic: 0.5, taste.Feminine: 0.6,
				taste.Bold: 0.8, taste.Colourful: 0.8, taste.Romantic: 0.5,
			}),
		dress("DRESS_07", "Lune Slip Dress", OccasionFestive, LengthMidi, "champagne", 199,
			"Bias-cut champagne silk, no ornament — the restrained, modern way to dress up.",
			personalization.Vector{
				taste.Festive: 0.7, taste.Modern: 0.7, taste.Minimalistic: 0.6, taste.Feminine: 0.5,
				taste.Romantic: 0.5, taste.Edgy: 0.3, taste.Colourful: 0.3,
			}),
		dress("DRESS_08", "Odette Tulle Ballgown", OccasionFestive, LengthMaxi, "blush", 389,
			"Layered blush tulle over a full skirt — unapologetically romantic, the most opulent piece in the catalog.",
			personalization.Vector{
				taste.Festive: 0.95, taste.Opulent: 0.95, taste.Feminine: 0.95,
				taste.Classic: 0.6, taste.Minimalistic: -0.9,
				taste.Romantic: 0.9, taste.Bold: 0.5, taste.Colourful: 0.3,
			}),
		dress("DRESS_09", "Harbour Shirt Dress", OccasionCasual, LengthMidi, "sky", 79,
			"Crisp sky-blue cotton, collar and buttons — plain, practical everyday wear.",
			personalization.Vector{
				taste.Casual: 0.9, taste.Minimalistic: 0.6, taste.Classic: 0.3,
				taste.Structured: 0.4, taste.Colourful: 0.3,
			}),
		dress("DRESS_10", "Sunday Tee Dress", OccasionCasual, LengthMini, "grey", 49,
			"Grey jersey cut like a long t-shirt — the most stripped-back, fuss-free thing on the rail.",
			personalization.Vector{
				taste.Casual: 0.95, taste.Minimalistic: 0.85, taste.Modern: 0.5,
				taste.Edgy: 0.4,
			}),
		dress("DRESS_11", "Meadow Smock Dress", OccasionCasual, LengthMaxi, "sand", 99,
			"Loose sand linen smock, ankle length — easy bohemian summer wear.",
			personalization.Vector{
				taste.Casual: 0.85, taste.Minimalistic: 0.5, taste.Feminine: 0.4,
				taste.Bohemian: 0.8, taste.Romantic: 0.2,
			}),
		dress("DRESS_12", "Primrose Tea Dress", OccasionCasual, LengthMidi, "rose", 89,
			"Rose floral print, forties silhouette — nostalgic and feminine, the dressiest piece on the casual rail.",
			personalization.Vector{
				taste.Casual: 0.6, taste.Feminine: 0.8, taste.Classic: 0.6,
				taste.Bohemian: 0.4, taste.Romantic: 0.7, taste.Retro: 0.9, taste.Bold: 0.4, taste.Colourful: 0.6,
			}),
		dress("DRESS_13", "Carter Belted Shirt Dress", OccasionBusiness, LengthMidi, "camel", 149,
			"Camel cotton shirt dress with a collar, buttons and a self belt — practical, classic office wear.",
			personalization.Vector{
				taste.Business: 0.7, taste.Classic: 0.6, taste.Structured: 0.5,
				taste.Minimalistic: 0.4, taste.Casual: 0.3,
			}),
		dress("DRESS_14", "Chancery Pencil Dress", OccasionBusiness, LengthMidi, "navy", 179,
			"Navy pinstripe pencil dress with sharp shoulders — traditional, structured power dressing.",
			personalization.Vector{
				taste.Business: 0.9, taste.Classic: 0.8, taste.Structured: 0.8,
				taste.Bold: 0.3, taste.Retro: 0.3,
			}),
		dress("DRESS_15", "Juniper Satin Dress", OccasionFestive, LengthMidi, "emerald", 229,
			"Emerald satin, softly draped — elegant evening wear, romantic without the frills.",
			personalization.Vector{
				taste.Festive: 0.8, taste.Romantic: 0.6, taste.Feminine: 0.7, taste.Opulent: 0.5,
				taste.Classic: 0.4, taste.Colourful: 0.5,
			}),
		dress("DRESS_16", "Flamingo Feather Mini", OccasionFestive, LengthMini, "blush", 259,
			"Blush mini with a feather hem — playful, glamorous party wear.",
			personalization.Vector{
				taste.Festive: 0.9, taste.Opulent: 0.7, taste.Feminine: 0.8, taste.Bold: 0.7,
				taste.Romantic: 0.5, taste.Colourful: 0.4, taste.Minimalistic: -0.6,
			}),
		dress("DRESS_17", "Fenna Knit Dress", OccasionCasual, LengthMini, "grey", 69,
			"Grey rib-knit jumper dress — warm, simple, made for the weekend.",
			personalization.Vector{
				taste.Casual: 0.9, taste.Minimalistic: 0.7, taste.Modern: 0.4, taste.Classic: 0.2,
			}),
		dress("DRESS_18", "Rowan Pinafore Dress", OccasionCasual, LengthMidi, "indigo", 79,
			"Indigo denim pinafore with patch pockets — utilitarian and a little playful.",
			personalization.Vector{
				taste.Casual: 0.85, taste.Edgy: 0.4, taste.Retro: 0.4, taste.Structured: 0.3,
				taste.Bold: 0.2,
			}),
	}
}
