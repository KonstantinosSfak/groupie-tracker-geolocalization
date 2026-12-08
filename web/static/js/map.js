// Tour map for the artist page.
//
// (1–2 lines: what this file does, and that the "Every stop" cards
//  still work if this script never runs.)

(function () {
    "use strict";

    // ---- page elements ----
    const status = document.getElementById("map-status");
    const cards = document.querySelectorAll(".concert-card[data-location]");
    if (!status || cards.length === 0) return;
    
    const ENDPOINT = "/api/geocode";

    // ---- status line ----

    function setStatus(text) {
        status.textContent = text;
    }

    // ---- one location ----

   async function locate(key) {
        try {
            const response = await fetch(ENDPOINT + "?location=" + encodeURIComponent(key));
            if (!response.ok) return null;
            return await response.json();
        } catch (err) {
            return null;
        }
    }

    // ---- all cards ----

    async function placeAll() {
        const total = cards.length;
        const notFound = [];
        let done = 0;
        
        for (const card of cards) {
            const key = card.dataset.location;
            const label = card.querySelector("h3").textContent;
            const place = await locate(key);
            if (place === null) notFound.push(label);
            done++;
            setStatus("Placing concerts on the map… " + done + " of " + total);
        }
        if (notFound.length === 0) {
            setStatus("All " + total + " locations placed.");
        } else {
            const found = total - notFound.length
            setStatus("Placed " + found + " of " + total + " locations. Not found: " + notFound.join(", ") + ".");
        }
    }

    placeAll();
})();