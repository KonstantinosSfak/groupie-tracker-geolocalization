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
