// Tour map for the artist page. Reads each "Every stop" card's location key,
// asks /api/geocode for its coordinates one at a time and reports progress in
// #map-status. The cards are plain HTML and work the same if this never runs.

(function () {
    "use strict";

    // ---- page elements ----
    const status = document.getElementById("map-status");
    const cards = document.querySelectorAll(".concert-card[data-location]");
    if (!status || cards.length === 0) return;
    if (typeof L === "undefined") {
        setStatus("The map could not be loaded.");
        return;
    }

    // ---- map ----
    // OSM tile policy: this exact tile URL and a visible attribution. The
    // world view is temporary until the pins are placed (fitBounds, step 15).
    const map = L.map("concert-map");
    L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", { attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'}).addTo(map);
    map.setView([20, 0], 2);
    const ENDPOINT = "/api/geocode";

    // ---- status line ----

    function setStatus(text) {
        status.textContent = text;
    }

    // ---- one location ----

    // popupFor builds a pin's popup from its card: "Stop <n>", the label and
    // one line per date. Elements filled with textContent, never an HTML
    // string, so a name from the API can never run as markup (XSS).
    function popupFor(card, number) {
        const box = document.createElement("div");
        box.className = "pin-popup";
        const stop = document.createElement("p");
        stop.className = "pin-stop";
        stop.textContent = "Stop " + number;
        box.appendChild(stop);
        const name = document.createElement("p");
        name.className = "pin-label";
        name.textContent = card.querySelector("h3").textContent;
        box.appendChild(name);

        for (const time of card.querySelectorAll("time")) {
            const date = document.createElement("p");
            date.className = "pin-date";
            date.textContent = time.textContent;
            box.appendChild(date);
        }
        return box;
    }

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
            if (place === null) {
                notFound.push(label);
            } else {
                const marker = L.marker([place.lat, place.lon]).addTo(map);
                marker.bindPopup(popupFor(card, done + 1));

                const tip = document.createElement("span");
                tip.textContent = label;
                marker.bindTooltip(tip, { direction: "top" });
            }
            done++;
            setStatus("Placing concerts on the map… " + done + " of " + total);
        }
        if (notFound.length === 0) {
            setStatus("All " + total + " locations placed.");
        } else {
            const found = total - notFound.length;
            setStatus("Placed " + found + " of " + total + " locations. Not found: " + notFound.join(", ") + ".");
        }
    }

    placeAll();
})();
