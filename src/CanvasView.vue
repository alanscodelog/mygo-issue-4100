<template>
	<div
		ref="viewport"
		class="viewport"
		@pointerdown="start"
		@pointermove="move"
		@pointerup="end"
		@pointercancel="end"
	>
		<svg class="grid" :width="size.w" :height="size.h" aria-hidden="true">
			<defs>
				<pattern id="grid-main" patternUnits="userSpaceOnUse" :x="lattice.main.x" :y="lattice.main.y" :width="lattice.main.size" :height="lattice.main.size">
					<circle :cx="lattice.radius" :cy="lattice.radius" :r="lattice.radius" />
				</pattern>
				<pattern id="grid-sub" patternUnits="userSpaceOnUse" :x="lattice.sub.x" :y="lattice.sub.y" :width="lattice.sub.size" :height="lattice.sub.size">
					<circle :cx="lattice.radius" :cy="lattice.radius" :r="lattice.radius" />
				</pattern>
			</defs>
			<rect fill="url(#grid-main)" :width="size.w" :height="size.h" />
			<rect fill="url(#grid-sub)" :width="size.w" :height="size.h" :opacity="lattice.progress" />
			<circle class="origin" :cx="lattice.origin.x" :cy="lattice.origin.y" :r="lattice.radius + 1" />
		</svg>
	</div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue"

const spacing = 100
const factor = 10
const dot = 2
const zoom = 1

const viewport = ref<HTMLElement | null>(null)
const panX = ref(0)
const panY = ref(0)
const size = reactive({ w: 0, h: 0 })
let press: { clientX: number, clientY: number, panX: number, panY: number } | undefined

const lattice = computed(() => {
	const logZ = Math.log(zoom) / Math.log(factor)
	const level = Math.floor(logZ)
	const progress = logZ - level
	const radius = dot / 2
	const ox = panX.value + size.w / 2
	const oy = panY.value + size.h / 2
	const step = (s: number) => ({
		size: s,
		x: (((ox % s) + s) % s) - radius,
		y: (((oy % s) + s) % s) - radius
	})
	const mainSize = (spacing / factor ** level) * zoom
	return {
		main: step(mainSize),
		sub: step(mainSize / factor),
		progress,
		radius,
		origin: { x: ox, y: oy }
	}
})

function capture(node: HTMLElement, pointerId: number): void {
	try {
		node.setPointerCapture(pointerId)
	} catch {}
}

function start(e: PointerEvent): void {
	if (e.button !== 0 && e.button !== 1) return
	capture(e.currentTarget as HTMLElement, e.pointerId)
	press = { clientX: e.clientX, clientY: e.clientY, panX: panX.value, panY: panY.value }
}

function move(e: PointerEvent): void {
	if (press === undefined) return
	panX.value = press.panX + (e.clientX - press.clientX)
	panY.value = press.panY + (e.clientY - press.clientY)
}

function end(): void {
	press = undefined
}

onMounted(() => {
	const el = viewport.value!
	const observer = new ResizeObserver(() => {
		size.w = el.clientWidth
		size.h = el.clientHeight
	})
	observer.observe(el)
})
</script>

<style scoped>
.viewport {
	position: absolute;
	inset: 0;
	overflow: hidden;
	touch-action: none;
	background: #121212;
}
.grid {
	position: absolute;
	inset: 0;
	fill: #ab74ff;
	opacity: 0.7;
	stroke: none;
	pointer-events: none;
}
.origin {
	fill: #e3d3ff;
}
</style>
