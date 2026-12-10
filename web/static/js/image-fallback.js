/**
 * showImageFallback swaps a broken artist image for its data-fallback-src.
 * The attribute is removed first, so a broken fallback cannot loop.
 * @param {HTMLImageElement} image
 */
function showImageFallback(image) {
    const fallback = image.dataset.fallbackSrc;
    if (!fallback) return;
    image.removeAttribute("data-fallback-src");
    image.src = fallback;
}

document.addEventListener("error", (event) => {
    if (event.target instanceof HTMLImageElement) {
        showImageFallback(event.target);
    }
}, true);

document.querySelectorAll("img[data-fallback-src]").forEach((image) => {
    if (image.complete && image.naturalWidth === 0) {
        showImageFallback(image);
    }
});
