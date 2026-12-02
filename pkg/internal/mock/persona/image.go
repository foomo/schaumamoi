package persona

import (
	"strings"

	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
)

// ImagePath is where the persona's photo is, relative to mock.FixtureDir: a whole-body
// portrait at home, made by the photos command from images/persona_<name>.prompt-fragment.md
// and committed.
func (p Persona) ImagePath() string {
	return catalog.ImageDir + "/persona_" + strings.ToLower(p.Name) + ".jpg"
}
