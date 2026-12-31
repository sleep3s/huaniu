package main

import "github.com/egoist/mygo/ui"

// svgIcon wraps a 24×24 icon body (stroke = currentColor) into an SVG MyGo parses once.
func svgIcon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	icoPlay         = svgIcon(`<path d="M8 5.2v13.6a0.9 0.9 0 0 0 1.4 0.75l10.4-6.8a0.9 0.9 0 0 0 0-1.5L9.4 4.45A0.9 0.9 0 0 0 8 5.2z" fill="currentColor" stroke="none"/>`)
	icoPause        = svgIcon(`<rect x="6.6" y="5" width="3.8" height="14" rx="1.5" fill="currentColor" stroke="none"/><rect x="13.6" y="5" width="3.8" height="14" rx="1.5" fill="currentColor" stroke="none"/>`)
	icoPrev         = svgIcon(`<path d="M6.2 5.4v13.2" stroke-width="2.2"/><path d="M19.4 6.1v11.8a0.8 0.8 0 0 1-1.25 0.66L9.3 12.66a0.8 0.8 0 0 1 0-1.32l8.85-5.9a0.8 0.8 0 0 1 1.25 0.66z" fill="currentColor" stroke="none"/>`)
	icoNext         = svgIcon(`<path d="M17.8 5.4v13.2" stroke-width="2.2"/><path d="M4.6 6.1v11.8a0.8 0.8 0 0 0 1.25 0.66l8.85-5.9a0.8 0.8 0 0 0 0-1.32L5.85 5.44a0.8 0.8 0 0 0-1.25 0.66z" fill="currentColor" stroke="none"/>`)
	icoShuffle      = svgIcon(`<path d="M3 7h3.1c1.7 0 3.3 0.9 4.2 2.4l3.4 5.2c0.9 1.5 2.5 2.4 4.2 2.4H21"/><path d="M18.4 14.4 21 17l-2.6 2.6"/><path d="M3 17h3.1c1.7 0 3.3-0.9 4.2-2.4l0.7-1.1"/><path d="M14 10.5l0.7-1.1C15.6 7.9 17.2 7 18.9 7H21"/><path d="M18.4 4.4 21 7l-2.6 2.6"/>`)
	icoRepeat       = svgIcon(`<path d="M17 2.8 20.2 6 17 9.2"/><path d="M4 11.2V9.4A3.4 3.4 0 0 1 7.4 6h12.8"/><path d="M7 21.2 3.8 18 7 14.8"/><path d="M20 12.8v1.8a3.4 3.4 0 0 1-3.4 3.4H3.8"/>`)
	icoRepeatOne    = svgIcon(`<path d="M17 2.8 20.2 6 17 9.2"/><path d="M4 11.2V9.4A3.4 3.4 0 0 1 7.4 6h12.8"/><path d="M7 21.2 3.8 18 7 14.8"/><path d="M20 12.8v1.8a3.4 3.4 0 0 1-3.4 3.4H3.8"/><path d="M11.5 10.3 13.2 9v5.6" stroke-width="2.1"/>`)
	icoHeart        = svgIcon(`<path d="M12 20.2s-7.4-4.5-9.3-8.7C1.3 8 3.2 4.5 6.7 4.5c2.1 0 3.9 1.1 5.3 3 1.4-1.9 3.2-3 5.3-3 3.5 0 5.4 3.5 4 7-1.9 4.2-9.3 8.7-9.3 8.7z"/>`)
	icoHeartFill    = svgIcon(`<path d="M12 20.2s-7.4-4.5-9.3-8.7C1.3 8 3.2 4.5 6.7 4.5c2.1 0 3.9 1.1 5.3 3 1.4-1.9 3.2-3 5.3-3 3.5 0 5.4 3.5 4 7-1.9 4.2-9.3 8.7-9.3 8.7z" fill="currentColor"/>`)
	icoVolume       = svgIcon(`<path d="M4 9.4v5.2h3.4l4.7 3.9V5.5L7.4 9.4z" fill="currentColor" stroke="none"/><path d="M15.4 9a4.3 4.3 0 0 1 0 6"/><path d="M18 6.6a7.8 7.8 0 0 1 0 10.8"/>`)
	icoVolumeLow    = svgIcon(`<path d="M4 9.4v5.2h3.4l4.7 3.9V5.5L7.4 9.4z" fill="currentColor" stroke="none"/><path d="M15.4 9a4.3 4.3 0 0 1 0 6"/>`)
	icoVolumeMute   = svgIcon(`<path d="M4 9.4v5.2h3.4l4.7 3.9V5.5L7.4 9.4z" fill="currentColor" stroke="none"/><path d="M16 9.6l5 4.8M21 9.6l-5 4.8"/>`)
	icoPlus         = svgIcon(`<path d="M12 5v14M5 12h14"/>`)
	icoFolderPlus   = svgIcon(`<path d="M3.5 7.6a2 2 0 0 1 2-2h4l2 2.4h7a2 2 0 0 1 2 2v7.4a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2z"/><path d="M12 11v5M9.5 13.5h5"/>`)
	icoMusic        = svgIcon(`<path d="M9 17.6V5.8l10-2.2v11.8"/><circle cx="6.5" cy="17.8" r="2.6"/><circle cx="16.5" cy="15.4" r="2.6"/>`)
	icoDisc         = svgIcon(`<circle cx="12" cy="12" r="8.6"/><circle cx="12" cy="12" r="2.2" fill="currentColor" stroke="none"/><path d="M12 5.2a6.8 6.8 0 0 1 6.4 4.5"/>`)
	icoMic          = svgIcon(`<rect x="9" y="3.2" width="6" height="10.6" rx="3"/><path d="M5.8 11.2a6.2 6.2 0 0 0 12.4 0"/><path d="M12 17.4v3.4"/>`)
	icoQueue        = svgIcon(`<path d="M4 6.5h8M4 11h6M4 15.5h6"/><path d="M17.5 5.2v9.2"/><circle cx="15" cy="15.6" r="2.4" fill="currentColor" stroke="none"/>`)
	icoX            = svgIcon(`<path d="M6.2 6.2l11.6 11.6M17.8 6.2 6.2 17.8"/>`)
	icoTrash        = svgIcon(`<path d="M4.5 7h15M9.5 7V5.3c0-0.7 0.6-1.3 1.3-1.3h2.4c0.7 0 1.3 0.6 1.3 1.3V7M6.6 7l0.8 11.1c0.1 1 0.9 1.9 2 1.9h5.2c1.1 0 1.9-0.9 2-1.9L17.4 7M10 11v5M14 11v5"/>`)
	icoCheck        = svgIcon(`<path d="M5 12.5l4.3 4.3L19 7"/>`)
	icoSearch       = svgIcon(`<circle cx="11" cy="11" r="6.6"/><path d="M15.8 15.8 20.5 20.5"/>`)
	icoLibrary      = svgIcon(`<rect x="3.8" y="4.8" width="3.6" height="14.4" rx="1.2"/><rect x="10.2" y="4.8" width="3.6" height="14.4" rx="1.2"/><path d="M16.2 6.2l3.1 12.2"/>`)
	icoPalette      = svgIcon(`<path d="M12 3.2a8.8 8.8 0 1 0 0 17.6c1.1 0 2-.8 2-1.8 0-.6-.2-1-.5-1.4-.3-.4-.4-.8-.4-1.2 0-1 .8-1.8 1.8-1.8h2.1a4 4 0 0 0 4-4c0-4.3-4-7.4-9-7.4z"/><circle cx="7.6" cy="11.2" r="1.1" fill="currentColor" stroke="none"/><circle cx="9.8" cy="7.6" r="1.1" fill="currentColor" stroke="none"/><circle cx="14.2" cy="7.4" r="1.1" fill="currentColor" stroke="none"/>`)
	icoPencil       = svgIcon(`<path d="M4 20l4.2-1 10.4-10.4a2 2 0 0 0 0-2.8l-.4-.4a2 2 0 0 0-2.8 0L5 15.8 4 20z"/><path d="M13.6 6.6l3.8 3.8"/>`)
	icoWave         = svgIcon(`<path d="M3 12c2 0 2-6 4-6s2 12 4 12 2-12 4-12 2 6 4 6c1 0 1.4-2.4 2-3"/>`)
	icoChevronRight = svgIcon(`<path d="M9.5 6l6 6-6 6"/>`)
	icoPanel        = svgIcon(`<rect x="3.5" y="4.5" width="17" height="15" rx="2.6"/><path d="M14.5 4.5v15"/>`)
)
