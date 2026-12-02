package catalog

import (
	"github.com/foomo/schaumamoi/pkg/internal/mock/taste"
	"github.com/foomo/schaumamoi/pkg/personalization"
)

// Trousers is the trouser rail, four per occasion, cut against the same dimensions as
// the dresses so one taste can rank both. Two of the personas land here rather than on
// a dress: Lena on the joggers, Mira on the cigarette trousers — see TestPersonaTopMatch.
func Trousers() []Item {
	return []Item{
		trousers("TROUSERS_01", "Temple Pleated Trousers", OccasionBusiness, LengthFull, "navy", 169,
			"Front-pleated navy wool, high waist and a pressed straight leg — classic boardroom tailoring.",
			personalization.Vector{
				taste.Business: 0.9, taste.Classic: 0.8, taste.Structured: 0.8,
				taste.Retro: 0.4, taste.Minimalistic: 0.4,
			}),
		trousers("TROUSERS_02", "Grid Cigarette Trousers", OccasionBusiness, LengthAnkle, "black", 149,
			"Slim black cigarette trousers with a sharp crease and nothing else — modern, minimal, a little severe.",
			personalization.Vector{
				taste.Business: 0.8, taste.Modern: 0.9, taste.Minimalistic: 0.85,
				taste.Structured: 0.8, taste.Edgy: 0.7, taste.Classic: -0.3,
			}),
		trousers("TROUSERS_03", "Riviera Wide-Leg Trousers", OccasionBusiness, LengthFull, "camel", 159,
			"Fluid camel crepe, high waist and a wide seventies leg — softly feminine office wear.",
			personalization.Vector{
				taste.Business: 0.6, taste.Retro: 0.75, taste.Feminine: 0.5,
				taste.Classic: 0.4, taste.Romantic: 0.3, taste.Bold: 0.3,
			}),
		trousers("TROUSERS_04", "Windsor Check Trousers", OccasionBusiness, LengthFull, "grey", 179,
			"Prince of Wales check with a straight leg — traditional suiting with a little pattern.",
			personalization.Vector{
				taste.Business: 0.8, taste.Classic: 0.75, taste.Structured: 0.7,
				taste.Retro: 0.5, taste.Bold: 0.3, taste.Colourful: 0.2,
			}),
		trousers("TROUSERS_05", "Glitterball Sequin Flares", OccasionFestive, LengthFull, "silver", 239,
			"Silver sequins head to toe, flared from the knee — seventies disco, loud and shiny.",
			personalization.Vector{
				taste.Festive: 0.9, taste.Opulent: 0.85, taste.Bold: 0.9, taste.Retro: 0.6,
				taste.Colourful: 0.6, taste.Feminine: 0.4, taste.Minimalistic: -0.7,
			}),
		trousers("TROUSERS_06", "Palermo Velvet Palazzo", OccasionFestive, LengthFull, "plum", 219,
			"Plum velvet palazzo, wide and floor-sweeping — rich, romantic evening wear.",
			personalization.Vector{
				taste.Festive: 0.85, taste.Opulent: 0.8, taste.Feminine: 0.7, taste.Romantic: 0.6,
				taste.Bold: 0.5, taste.Colourful: 0.6, taste.Classic: 0.3,
			}),
		trousers("TROUSERS_07", "Soirée Tuxedo Trousers", OccasionFestive, LengthFull, "black", 199,
			"Black tuxedo trousers with a satin side stripe — sharp, modern eveningwear.",
			personalization.Vector{
				taste.Festive: 0.7, taste.Modern: 0.7, taste.Structured: 0.7,
				taste.Minimalistic: 0.5, taste.Edgy: 0.5, taste.Classic: 0.3,
			}),
		trousers("TROUSERS_08", "Medici Brocade Trousers", OccasionFestive, LengthCropped, "gold", 209,
			"Gold brocade, slim and cropped above the ankle — ornate fabric on a sharp line.",
			personalization.Vector{
				taste.Festive: 0.8, taste.Opulent: 0.7, taste.Bold: 0.6, taste.Colourful: 0.5,
				taste.Structured: 0.5, taste.Retro: 0.3, taste.Classic: 0.3,
			}),
		trousers("TROUSERS_09", "Mile Straight Jeans", OccasionCasual, LengthFull, "indigo", 89,
			"Mid-blue denim, straight leg, five pockets — the everyday default.",
			personalization.Vector{
				taste.Casual: 0.9, taste.Classic: 0.5, taste.Minimalistic: 0.5,
				taste.Structured: 0.4,
			}),
		trousers("TROUSERS_10", "Haven Joggers", OccasionCasual, LengthAnkle, "grey", 59,
			"Grey jersey joggers with a drawstring and cuffs — comfort first, the opposite of dressed up.",
			personalization.Vector{
				taste.Casual: 0.95, taste.Minimalistic: 0.85, taste.Modern: 0.6,
				taste.Edgy: 0.4, taste.Opulent: -0.5,
			}),
		trousers("TROUSERS_11", "Dune Linen Trousers", OccasionCasual, LengthFull, "olive", 79,
			"Loose olive linen, drawstring waist and a relaxed wide leg — easy bohemian summer wear.",
			personalization.Vector{
				taste.Casual: 0.85, taste.Bohemian: 0.8, taste.Minimalistic: 0.4,
				taste.Feminine: 0.3, taste.Romantic: 0.2,
			}),
		trousers("TROUSERS_12", "Field Cargo Trousers", OccasionCasual, LengthFull, "khaki", 95,
			"Khaki cotton cargos with patch pockets and a utility cut — practical and a bit tough.",
			personalization.Vector{
				taste.Casual: 0.8, taste.Edgy: 0.6, taste.Structured: 0.5,
				taste.Modern: 0.4, taste.Bold: 0.3,
			}),
		trousers("TROUSERS_13", "Atrium Wide-Leg Trousers", OccasionBusiness, LengthFull, "charcoal", 189,
			"Charcoal wool, high waist and a crisp wide leg with a sharp crease — modern tailoring.",
			personalization.Vector{
				taste.Business: 0.8, taste.Modern: 0.7, taste.Structured: 0.7,
				taste.Minimalistic: 0.6, taste.Edgy: 0.3,
			}),
		trousers("TROUSERS_14", "Ledger Suit Trousers", OccasionBusiness, LengthFull, "navy", 159,
			"Navy suiting with a pressed crease and a straight leg — classic and dependable.",
			personalization.Vector{
				taste.Business: 0.85, taste.Classic: 0.8, taste.Structured: 0.75,
				taste.Minimalistic: 0.3,
			}),
		trousers("TROUSERS_15", "Lola Velvet Flares", OccasionFestive, LengthFull, "burgundy", 229,
			"Burgundy velvet, flared from the knee — seventies glamour for the evening.",
			personalization.Vector{
				taste.Festive: 0.85, taste.Opulent: 0.75, taste.Retro: 0.7, taste.Bold: 0.6,
				taste.Feminine: 0.5, taste.Romantic: 0.4, taste.Colourful: 0.5,
			}),
		trousers("TROUSERS_16", "Gala Cigarette Trousers", OccasionFestive, LengthAnkle, "champagne", 179,
			"Champagne satin cigarette trousers with a crease — sleek, minimal evening wear.",
			personalization.Vector{
				taste.Festive: 0.7, taste.Modern: 0.7, taste.Minimalistic: 0.6,
				taste.Feminine: 0.4, taste.Edgy: 0.3,
			}),
		trousers("TROUSERS_17", "Canyon Corduroy Trousers", OccasionCasual, LengthFull, "camel", 89,
			"Camel corduroy with a wide, soft leg — retro and easy-going.",
			personalization.Vector{
				taste.Casual: 0.85, taste.Retro: 0.6, taste.Bohemian: 0.5, taste.Classic: 0.3,
			}),
		trousers("TROUSERS_18", "Sprint Track Pants", OccasionCasual, LengthAnkle, "black", 65,
			"Black jersey track pants with a side stripe and cuffs — sporty, minimal, fuss-free.",
			personalization.Vector{
				taste.Casual: 0.9, taste.Minimalistic: 0.8, taste.Modern: 0.6, taste.Edgy: 0.5,
			}),
	}
}
