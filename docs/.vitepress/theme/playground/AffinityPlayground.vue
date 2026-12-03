<script setup lang="ts">
// The affinity playground: the test shop, ranked in the browser by the shop's own Go code
// (pkg/internal/playground, compiled to WebAssembly by `mise run docs:wasm`). Nothing here
// scores anything: every order and every score comes from schaumamoi.rank. Nothing is
// tracked either: the page sends no events, and choosing a persona or moving a slider only
// re-ranks.
import { computed, onMounted, reactive, ref, watch } from 'vue'
import wasmURL from '../../../.exhibits/playground.wasm?url'
import execURL from '../../../.exhibits/wasm_exec.js?url'

type Vector = Record<string, number>
interface Node { name: string; path: string; children?: Node[] }
interface Item {
	id: string; name: string; department: string; category: string; price: number
	colour: string; brand: string; description: string; attractor: Vector; image: string; drawing: string
}
interface Persona { name: string; description: string; affinity: Vector; image?: string }
interface Dimension { name: string; departments: string[] }
interface Shop {
	tree: Node[]; items: Item[]; personas: Persona[]; dimensions: Dimension[]
	weights: Record<string, Vector>
}
interface Ranked { id: string; score: number }

// what wasm_exec.js and the Go program put on the window
const go = () => window as unknown as {
	Go?: new () => { importObject: WebAssembly.Imports; run(i: WebAssembly.Instance): Promise<void> }
	schaumamoi?: { data(): string; rank(path: string, vector: string): string; blend(weights: string): string }
}

// the pictures the tests copy into the docs, bundled by Vite: every product's and persona's
// photo, and every product's drawing, which the "photos" switch can turn back to
const glob = { ...import.meta.glob('../../../.exhibits/images/*.jpg', { eager: true, query: '?url', import: 'default' }), ...import.meta.glob('../../../.exhibits/images/*.svg', { eager: true, query: '?url', import: 'default' }) } as Record<string, string>
const image = (path?: string) => (path ? glob[`../../../.exhibits/${path}`] : undefined)
const showPhotos = ref(true)
const picture = (item: Item) => image(showPhotos.value ? item.image : item.drawing)

const shop = ref<Shop>()
const failed = ref<string>()
const path = ref('')
const personaName = ref('Kate')
const vector = reactive<Vector>({})

// where the vector comes from: a persona, edited dimension by dimension, or products the
// shopper picks from the listings, blended by Go into the weighted average of their vectors
const mode = ref<'personas' | 'products'>('personas')
const chosen = ref<{ id: string; weight: number }[]>([])

const persona = computed(() => shop.value?.personas.find((p) => p.name === personaName.value))
const items = computed(() => new Map(shop.value?.items.map((i) => [i.id, i])))

// the place in the tree, and the categories below it (itself, if it is one)
const nodes = computed(() => {
	const all: Node[] = []
	const walk = (ns: Node[] = []) => ns.forEach((n) => { all.push(n); walk(n.children) })
	walk(shop.value?.tree)
	return all
})
const node = computed(() => nodes.value.find((n) => n.path === path.value))
const categories = computed(() => {
	const leaves: string[] = []
	const walk = (n?: Node) => { if (!n) return; if (!n.children?.length) leaves.push(n.name); n.children?.forEach(walk) }
	walk(node.value)
	return leaves
})

// what the listing weighs: the dimensions its categories name, and the weight when it is one
const weighed = computed(() => {
	const out = new Map<string, number | undefined>()
	for (const c of categories.value) {
		for (const [d, w] of Object.entries(shop.value?.weights[c] ?? {})) {
			out.set(d, categories.value.length === 1 ? w : undefined)
		}
	}
	return out
})

const groups = computed(() => {
	const departments = shop.value?.tree[0].children?.map((d) => d.name) ?? []
	const label = (ds: string[]) => (ds.length === departments.length ? 'Both departments' : `${ds.join(', ')} only`)
	const out = new Map<string, Dimension[]>()
	for (const d of shop.value?.dimensions ?? []) {
		const key = label(d.departments)
		out.set(key, [...(out.get(key) ?? []), d])
	}
	return [...out].sort(([a], [b]) => (a.startsWith('Both') ? -1 : b.startsWith('Both') ? 1 : a.localeCompare(b)))
})

const modified = computed(() =>
	(shop.value?.dimensions ?? []).some((d) => round(vector[d.name] ?? 0) !== round(persona.value?.affinity[d.name] ?? 0)),
)

// the ranking, from Go, again whenever the place or the vector changes
const ranked = computed<(Ranked & { item: Item })[]>(() => {
	if (!shop.value || !go().schaumamoi) return []
	const taste: Vector = {}
	for (const [d, v] of Object.entries(vector)) if (v !== 0) taste[d] = v
	const out = JSON.parse(go().schaumamoi!.rank(path.value, JSON.stringify(taste)))
	if (!Array.isArray(out)) { failed.value = out.error; return [] }
	return out.map((r: Ranked) => ({ ...r, item: items.value.get(r.id)! }))
})

function round(v: number) { return Math.round(v * 100) / 100 }

// the products' own vectors, on request: each dimension of the attractor, strongest first,
// marked by whether the vector above agrees with it (both the same sign), disagrees, or
// says nothing about it. Only a sign: the scores themselves come from Go.
const showVectors = ref(false)

function attractor(item: Item) {
	return Object.entries(item.attractor)
		.sort(([a, x], [b, y]) => Math.abs(y) - Math.abs(x) || a.localeCompare(b))
		.map(([name, value]) => {
			const t = vector[name] ?? 0
			return { name, value, fit: t * value > 0 ? 'agrees' : t * value < 0 ? 'disagrees' : 'silent' }
		})
}

// switching tabs starts over: back to the persona's vector, or to an empty pick of products
function switchMode(m: 'personas' | 'products') {
	if (mode.value === m) return
	mode.value = m
	chosen.value = []
	if (m === 'personas') reset()
	else blend()
}

const isChosen = (id: string) => chosen.value.some((c) => c.id === id)
function toggleChosen(id: string) {
	chosen.value = isChosen(id) ? chosen.value.filter((c) => c.id !== id) : [...chosen.value, { id, weight: 1 }]
}

// the vector the picked products make, from Go: every slider set, to 0 where they say nothing
function blend() {
	const weights: Record<string, number> = {}
	for (const c of chosen.value) weights[c.id] = c.weight
	const out = JSON.parse(go().schaumamoi!.blend(JSON.stringify(weights)))
	if (out.error) { failed.value = out.error; return }
	for (const d of shop.value?.dimensions ?? []) vector[d.name] = out[d.name] ?? 0
}
watch(chosen, () => { if (mode.value === 'products') blend() }, { deep: true })

function load(name: string) {
	personaName.value = name
	reset()
}

function reset() {
	for (const d of shop.value?.dimensions ?? []) vector[d.name] = round(persona.value?.affinity[d.name] ?? 0)
}

// #<path>?persona=<name>: which listing for whom, so a view can be linked
function readHash() {
	const [p, query] = decodeURIComponent(location.hash.slice(1)).split('?')
	const who = new URLSearchParams(query ?? '').get('persona')
	if (nodes.value.some((n) => n.path === p)) path.value = p
	const match = shop.value?.personas.find((x) => x.name.toLowerCase() === who?.toLowerCase())
	if (match) personaName.value = match.name
}
watch([path, personaName], () => {
	if (!shop.value) return
	history.replaceState(history.state, '', `#${path.value}?persona=${personaName.value.toLowerCase()}`)
})

function loadScript(src: string) {
	return new Promise<void>((resolve, reject) => {
		if (go().Go) return resolve()
		const s = document.createElement('script')
		s.src = src
		s.onload = () => resolve()
		s.onerror = () => reject(new Error(`could not load ${src}`))
		document.head.appendChild(s)
	})
}

onMounted(async () => {
	try {
		if (!go().schaumamoi) {
			await loadScript(execURL)
			const runtime = new (go().Go!)()
			const response = await fetch(wasmURL)
			const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), runtime.importObject)
			void runtime.run(instance) // keeps running: main blocks to serve the calls
		}
		shop.value = JSON.parse(go().schaumamoi!.data())
		readHash()
		reset()
	} catch (e) {
		failed.value = String(e)
	}
})

const price = (v: number) => new Intl.NumberFormat('en-IE', { style: 'currency', currency: 'EUR' }).format(v)
</script>

<template>
	<div class="playground">
		<p v-if="failed" class="failed">The playground could not start: {{ failed }}</p>
		<p v-else-if="!shop" class="loading">Starting the shop's Go code in your browser…</p>

		<div v-else class="layout">
			<nav class="tree" aria-label="Categories">
				<template v-for="root in shop.tree" :key="root.path">
					<button :class="{ active: path === root.path }" @click="path = root.path">{{ root.name }}</button>
					<template v-for="dep in root.children" :key="dep.path">
						<button class="department" :class="{ active: path === dep.path }" @click="path = dep.path">{{ dep.name }}</button>
						<button
							v-for="cat in dep.children"
							:key="cat.path"
							class="category"
							:class="{ active: path === cat.path }"
							@click="path = cat.path"
						>{{ cat.name }}</button>
					</template>
				</template>
			</nav>

			<main>
				<div class="tabs" role="tablist" aria-label="Where the vector comes from">
					<button role="tab" :aria-selected="mode === 'personas'" :class="{ active: mode === 'personas' }" @click="switchMode('personas')">Personas</button>
					<button role="tab" :aria-selected="mode === 'products'" :class="{ active: mode === 'products' }" @click="switchMode('products')">From products</button>
				</div>

				<template v-if="mode === 'personas'">
				<section class="personas" aria-label="Persona">
					<button
						v-for="p in shop.personas"
						:key="p.name"
						class="persona"
						:class="{ active: p.name === personaName }"
						:title="p.description"
						@click="load(p.name)"
					>
						<img v-if="p.image" class="face" :src="image(p.image)" :alt="p.name" :title="`${p.name}, ${p.description}`">
						<span v-else class="nobody">?</span>
						<b>{{ p.name }}</b>
					</button>
				</section>
				<p class="note">
					<b>{{ persona?.name }}</b>: {{ persona?.description }}. Nothing on this page is tracked: choosing a persona or
					moving a slider sends no event, it only re-ranks the listing.
				</p>
				</template>

				<template v-else>
				<section class="personas chosen" aria-label="Products the vector is made of">
					<div v-if="!chosen.length" class="empty">
						<b>Make a taste out of products.</b>
						Add products from any listing below with <span class="plus">+</span>: the vector becomes the weighted average of
						their vectors, and every listing re-ranks by it. Give each a weight to lean towards it.
					</div>
					<div v-for="c in chosen" :key="c.id" class="persona pick">
						<img class="face" :src="picture(items.get(c.id)!)" :alt="items.get(c.id)!.name" :title="items.get(c.id)!.description">
						<button class="remove" :title="`remove ${items.get(c.id)!.name}`" @click="toggleChosen(c.id)">×</button>
						<b :title="items.get(c.id)!.name">{{ items.get(c.id)!.name }}</b>
						<label class="weight">
							<input v-model.number="c.weight" type="range" min="0" max="1" step="0.01" :aria-label="`weight of ${items.get(c.id)!.name}`">
							<span>{{ c.weight.toFixed(2) }}</span>
						</label>
					</div>
				</section>
				<p class="note">
					{{ chosen.length ? `Blended from ${chosen.length} product${chosen.length === 1 ? '' : 's'}, by weight.` : 'Nothing picked yet: an empty vector, the catalog order.' }}
					Nothing on this page is tracked: picking a product sends no event, it only re-ranks the listing.
				</p>
				</template>

				<details class="vector" open>
					<summary>
						Personalization vector
						<span v-if="mode === 'products'" class="modified">blended from the products above</span>
						<span v-else-if="modified" class="modified">modified</span>
						<button v-if="mode === 'personas' && modified" class="reset" @click.prevent="reset">reset to {{ persona?.name }}</button>
					</summary>
					<p class="hint">
						Highlighted: what {{ node?.name }} weighs{{ categories.length === 1 ? ', with its weight' : '' }}. Dimmed
						sliders don't change this listing.
					</p>
					<div v-for="[label, dims] in groups" :key="label" class="group">
						<h4>{{ label }}</h4>
						<label v-for="d in dims" :key="d.name" class="slider" :class="{ weighed: weighed.has(d.name) }">
							<span class="name">{{ d.name }}<small v-if="weighed.get(d.name) !== undefined"> ×{{ weighed.get(d.name)!.toFixed(2) }}</small></span>
							<input v-model.number="vector[d.name]" type="range" min="-1" max="1" step="0.01" :disabled="mode === 'products'">
							<span class="value">{{ (vector[d.name] ?? 0).toFixed(2) }}</span>
						</label>
					</div>
				</details>

				<div class="listing">
					<h2>{{ node?.name }} <small>{{ ranked.length }} products, by affinity</small></h2>
					<div class="toggles">
						<label class="toggle" title="the product photos, or the drawings the code makes">
							<input v-model="showPhotos" type="checkbox" role="switch">
							<span>photos</span>
						</label>
						<label class="toggle">
							<input v-model="showVectors" type="checkbox" role="switch">
							<span>product vectors</span>
						</label>
					</div>
				</div>
				<p v-if="showVectors" class="hint legend">
					Each product's attractor, strongest first. <i class="agrees" /> agrees with the vector above,
					<i class="disagrees" /> disagrees, <i class="silent" /> the vector says nothing about it.
				</p>
				<TransitionGroup name="rank" tag="ol" class="grid" :class="{ vectors: showVectors }">
					<li v-for="(r, i) in ranked" :key="r.id" class="card" :title="r.item.description">
						<span class="rank">{{ i + 1 }}</span>
						<button v-if="mode === 'products'" class="add" :class="{ added: isChosen(r.id) }" :title="isChosen(r.id) ? `remove ${r.item.name} from the taste` : `add ${r.item.name} to the taste`" @click="toggleChosen(r.id)">{{ isChosen(r.id) ? '✓' : '+' }}</button>
						<img :src="picture(r.item)" :alt="r.item.name" loading="lazy">
						<b>{{ r.item.name }}</b>
						<span class="meta">{{ r.item.category }} · {{ price(r.item.price) }}</span>
						<span class="score">{{ r.score.toFixed(2) }}</span>
						<ul v-if="showVectors" class="attractor">
							<li v-for="d in attractor(r.item)" :key="d.name" :class="d.fit" :title="`${d.name} ${d.value.toFixed(2)}`">
								<span class="dim">{{ d.name }}</span>
								<span class="bar"><i :style="{ [d.value < 0 ? 'right' : 'left']: '50%', width: `${Math.abs(d.value) * 50}%` }" /></span>
								<span class="v">{{ d.value.toFixed(2) }}</span>
							</li>
						</ul>
					</li>
				</TransitionGroup>
			</main>
		</div>
	</div>
</template>

<style scoped>
.playground { max-width: 1440px; margin: 0 auto; padding: 24px 24px 64px; }
.loading, .failed { color: var(--vp-c-text-2); padding: 48px 0; text-align: center; }
.failed { color: var(--vp-c-danger-1); }

.layout { display: grid; grid-template-columns: 200px minmax(0, 1fr); gap: 32px; align-items: start; }
.tree { position: sticky; top: calc(var(--vp-nav-height) + 16px); display: flex; flex-direction: column; gap: 2px; }
.tree button { text-align: left; padding: 6px 10px; border-radius: 6px; color: var(--vp-c-text-2); font-size: 14px; }
.tree button:hover { color: var(--vp-c-text-1); background: var(--vp-c-bg-soft); }
.tree button.active { color: var(--vp-c-brand-1); background: var(--vp-c-bg-soft); font-weight: 600; }
.tree .department { margin-top: 10px; font-weight: 600; color: var(--vp-c-text-1); }
.tree .category { padding-left: 22px; }

/* where the vector comes from: personas, or products picked from the listings */
.tabs { display: flex; gap: 4px; border-bottom: 1px solid var(--vp-c-divider); margin-bottom: 16px; }
.tabs button { padding: 8px 14px; font-size: 14px; font-weight: 600; color: var(--vp-c-text-2); border-bottom: 2px solid transparent; margin-bottom: -1px; }
.tabs button:hover { color: var(--vp-c-text-1); }
.tabs button.active { color: var(--vp-c-brand-1); border-bottom-color: var(--vp-c-brand-1); }

/* the personas, as large as the products below: the same grid, the same 3:4 pictures */
.personas { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 16px; }
.persona { display: flex; flex-direction: column; align-items: stretch; gap: 6px; padding: 0; border: 0; font-size: 13px; color: var(--vp-c-text-2); text-align: left; }
.persona:hover .face, .persona:hover .nobody { opacity: .85; }
.persona.active { color: var(--vp-c-text-1); }
.persona.active .face, .persona.active .nobody { outline: 3px solid var(--vp-c-brand-1); outline-offset: 2px; }
/* a persona photo is her whole figure at home, shown whole, 3:4 */
.persona .face, .persona .nobody { width: 100%; aspect-ratio: 3 / 4; border-radius: 8px; object-fit: cover; display: block; }
.persona .nobody { display: grid; place-items: center; background: var(--vp-c-bg-soft); font-size: 48px; color: var(--vp-c-text-3); }
/* the products a taste is made of, each with its weight */
.chosen .empty { grid-column: 1 / -1; padding: 28px 24px; border: 2px dashed var(--vp-c-divider); border-radius: 10px; color: var(--vp-c-text-2); font-size: 14px; line-height: 1.6; text-align: center; }
.chosen .empty b { display: block; color: var(--vp-c-text-1); font-size: 16px; margin-bottom: 4px; }
.plus { display: inline-grid; place-items: center; width: 20px; height: 20px; border-radius: 50%; background: var(--vp-c-brand-1); color: var(--vp-c-white, #fff); font-weight: 700; line-height: 1; }
.pick { position: relative; min-width: 0; }
/* a picked product's name on one line, cut short with an ellipsis; the full name on hover */
.pick b { display: block; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.pick .remove { position: absolute; top: 6px; right: 6px; width: 26px; height: 26px; border-radius: 50%; background: var(--vp-c-bg); color: var(--vp-c-text-1); font-size: 18px; line-height: 1; box-shadow: 0 1px 3px rgba(0, 0, 0, .2); }
.pick .remove:hover { color: var(--vp-c-danger-1); }
.weight { display: grid; grid-template-columns: minmax(0, 1fr) 36px; align-items: center; gap: 6px; font-size: 12px; font-variant-numeric: tabular-nums; }
.weight input { width: 100%; accent-color: var(--vp-c-brand-1); }
.weight span { text-align: right; }
.slider input:disabled { cursor: default; }

.note { color: var(--vp-c-text-2); font-size: 14px; margin: 8px 0 16px; }

.vector { border: 1px solid var(--vp-c-divider); border-radius: 10px; padding: 12px 16px; background: var(--vp-c-bg-soft); }
.vector summary { cursor: pointer; font-weight: 600; display: flex; align-items: center; gap: 10px; }
.modified { font-size: 12px; font-weight: 500; color: var(--vp-c-warning-1); }
.reset { font-size: 12px; padding: 2px 10px; border-radius: 999px; border: 1px solid var(--vp-c-divider); color: var(--vp-c-text-1); }
.reset:hover { border-color: var(--vp-c-brand-1); }
.hint { font-size: 13px; color: var(--vp-c-text-2); margin: 6px 0 4px; }
.group h4 { font-size: 12px; text-transform: uppercase; letter-spacing: .05em; color: var(--vp-c-text-3); margin: 12px 0 4px; }
.group { display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); column-gap: 24px; }
.group h4 { grid-column: 1 / -1; }
.slider { display: grid; grid-template-columns: 120px minmax(0, 1fr) 44px; align-items: center; gap: 8px; font-size: 13px; opacity: .45; }
.slider.weighed { opacity: 1; }
.slider .name small { color: var(--vp-c-text-3); }
.slider .value { text-align: right; font-variant-numeric: tabular-nums; color: var(--vp-c-text-2); }
.slider input { width: 100%; accent-color: var(--vp-c-brand-1); }

.listing { display: flex; align-items: baseline; justify-content: space-between; gap: 16px; flex-wrap: wrap; margin: 28px 0 12px; }
.listing h2 { font-size: 20px; margin: 0; border: 0; padding: 0; }
.listing small { font-size: 13px; font-weight: 400; color: var(--vp-c-text-2); margin-left: 8px; }
.toggles { display: flex; gap: 20px; flex-wrap: wrap; }
.toggle { display: inline-flex; align-items: center; gap: 8px; font-size: 13px; color: var(--vp-c-text-2); cursor: pointer; }
.toggle input { appearance: none; width: 32px; height: 18px; border-radius: 999px; background: var(--vp-c-divider); position: relative; cursor: pointer; transition: background .2s; }
.toggle input::after { content: ''; position: absolute; top: 2px; left: 2px; width: 14px; height: 14px; border-radius: 50%; background: var(--vp-c-bg); transition: transform .2s; }
.toggle input:checked { background: var(--vp-c-brand-1); }
.toggle input:checked::after { transform: translateX(14px); }
.toggle input:focus-visible { outline: 2px solid var(--vp-c-brand-1); outline-offset: 2px; }
.legend { margin: -4px 0 12px; }
.legend i, .attractor .bar i { display: inline-block; }
.legend i { width: 10px; height: 10px; border-radius: 2px; vertical-align: -1px; }

.attractor { list-style: none; padding: 0; margin: 6px 0 0; display: flex; flex-direction: column; gap: 2px; font-size: 11px; }
.attractor li { display: grid; grid-template-columns: minmax(0, 1fr) 44px 30px; align-items: center; gap: 4px; color: var(--vp-c-text-2); }
.attractor .dim { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.attractor .bar { position: relative; height: 6px; border-radius: 3px; background: var(--vp-c-bg-soft); }
.attractor .bar i { position: absolute; top: 0; bottom: 0; border-radius: 3px; }
.attractor .bar::after { content: ''; position: absolute; left: 50%; top: -1px; bottom: -1px; width: 1px; background: var(--vp-c-divider); }
.attractor .v { text-align: right; font-variant-numeric: tabular-nums; }
.agrees .bar i, .legend i.agrees { background: var(--vp-c-green-2, #3c9a5f); }
.disagrees .bar i, .legend i.disagrees { background: var(--vp-c-red-2, #d5393e); }
.silent .bar i, .legend i.silent { background: var(--vp-c-gray-1, #8b8b8b); }
.grid { list-style: none; padding: 0; margin: 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 16px; }
.grid.vectors { grid-template-columns: repeat(auto-fill, minmax(190px, 1fr)); }
.card { position: relative; display: flex; flex-direction: column; gap: 2px; font-size: 13px; background: var(--vp-c-bg); }
.card img { width: 100%; aspect-ratio: 3 / 4; object-fit: cover; border-radius: 8px; background: var(--vp-c-bg-soft); }
.card b { color: var(--vp-c-text-1); line-height: 1.3; margin-top: 4px; }
.card .meta { color: var(--vp-c-text-2); }
.card .score { font-variant-numeric: tabular-nums; color: var(--vp-c-brand-1); }
.card .add { position: absolute; top: 6px; right: 6px; z-index: 1; width: 30px; height: 30px; border-radius: 50%; background: var(--vp-c-brand-1); color: var(--vp-c-white, #fff); font-size: 20px; font-weight: 700; line-height: 1; box-shadow: 0 1px 3px rgba(0, 0, 0, .25); }
.card .add.added { background: var(--vp-c-bg); color: var(--vp-c-brand-1); font-size: 16px; }
.card .add:hover { transform: scale(1.08); }
.card .rank { position: absolute; top: 6px; left: 6px; min-width: 24px; padding: 0 6px; border-radius: 999px; background: var(--vp-c-bg); color: var(--vp-c-text-1); font-size: 12px; font-weight: 600; text-align: center; }

/* the re-sort, animated: Vue moves each card from where it was to where it is (FLIP) */
.rank-move { transition: transform .45s cubic-bezier(.2, .8, .2, 1); }
@media (prefers-reduced-motion: reduce) { .rank-move { transition: none; } }

@media (max-width: 760px) {
	.playground { padding: 16px 16px 48px; }
	.layout { grid-template-columns: minmax(0, 1fr); gap: 16px; }
	.tree { position: static; flex-direction: row; overflow-x: auto; padding-bottom: 4px; }
	.tree button { white-space: nowrap; }
	.tree .department { margin-top: 0; }
	.tree .category { padding-left: 10px; }
	.slider { grid-template-columns: 100px minmax(0, 1fr) 40px; }
	.grid, .personas { grid-template-columns: repeat(auto-fill, minmax(130px, 1fr)); gap: 12px; }
}
</style>
