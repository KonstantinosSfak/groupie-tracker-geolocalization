// Tour map for the artist page. Reads each "Every stop" card's location key,
// asks /api/geocode for its coordinates one at a time and reports progress in
// #map-status. The cards are plain HTML and work the same if this never runs.

(function () {
    "use strict";

    // ---- page elements ----
    const status = document.getElementById("map-status");
    const cards = document.querySelectorAll(".concert-card[data-location]");
    const legend = document.getElementById("tour-legs");
    if (!status || !legend || cards.length === 0) return;
    if (typeof L === "undefined") {
        setStatus("The map could not be loaded.");
        return;
    }

    // ---- map ----
    // The wheel scrolls the page until the visitor clicks the map (prd.md
    // §Zoom): otherwise scrolling down the long artist page would get
    // stuck zooming the map as soon as the pointer passes over it.
    const map = L.map("concert-map", { scrollWheelZoom: false });
    map.once("click", () => map.scrollWheelZoom.enable());
    // OSM tile policy: this exact tile URL and a visible attribution.
    L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", { attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'}).addTo(map);
    // The whole world while the pins load; placeAll then fits the view to
    // the pins. It stays as the fallback when no location is found.
    map.setView([20, 0], 2);
    const ENDPOINT = "/api/geocode";
    // Leg colours (notes.md D10): leg i uses PALETTE[i % 8]. Neighbours in
    // this order are very different, and so are the last and the first, so
    // two consecutive legs never share a colour, even after the wrap. Keep
    // the order when changing a colour.
    const PALETTE = ["#e07bff", "#4fd1c5", "#f6c35b", "#6cb6ff", "#ff7a85", "#9be37a", "#ff9bd2", "#ffa25c"];

    // ---- status line ----

    /**
     * setStatus shows text in the #map-status line (a role="status" live
     * region, so screen readers announce it). textContent, never HTML.
     * @param {string} text
     */
    function setStatus(text) {
        status.textContent = text;
    }

    // ---- one location ----

    /**
     * pinIcon draws the site logo's pin with the card number on it. The
     * viewBox ends just under the pin's tip, so iconAnchor [14, 36] (bottom
     * middle of the 28 × 36 box) sits exactly on the coordinates. An HTML
     * string is safe here: it holds only our SVG and our own integer.
     * @param {number} number card number shown on the pin
     * @returns {L.DivIcon}
     */
    function pinIcon(number) {
        return L.divIcon({
            className: "tour-pin",
            html: '<svg viewBox="-9 -10 18 23" aria-hidden="true"><path d="M0 -8.8 C-4.7 -8.8 -8 -5.4 -8 -.7 C-8 4.7 0 12.7 0 12.7 C0 12.7 8 4.7 8 -.7 C8 -5.4 4.7 -8.8 0 -8.8 Z"/></svg>'
                    + '<span class="tour-pin-number">' + number + '</span>',
            iconSize: [28, 36],
            iconAnchor: [14, 36],
            popupAnchor: [0, -32],
            tooltipAnchor: [0, -32],
        });
    }

    /**
     * arrowIcon draws a small triangle in a leg's colour, centred on the
     * leg's midpoint (iconAnchor [9, 9] is the middle of the 18 × 18 box).
     * The triangle is drawn pointing right, so angle 0 = right, the same as
     * Math.atan2. The rotation goes on the inner <svg>, not on the icon's
     * outer box: Leaflet moves that box into place with its own transform,
     * and a second transform there would overwrite it. An HTML string is
     * safe here: it holds only a PALETTE colour and our own number.
     * @param {string} colour leg colour, e.g. "#e07bff"
     * @param {number} angle direction in radians (0 = right, clockwise on screen)
     * @returns {L.DivIcon}
     */
    function arrowIcon(colour, angle) {
        return L.divIcon({
            className: "leg-arrow",
            html: '<svg viewBox="-6 -6 12 12" aria-hidden="true" style="transform: rotate(' + angle + 'rad)"><path d="M5 0 L-4 -4.5 L-4 4.5 Z" fill="' + colour + '"/></svg>',
            iconSize: [18, 18],
            iconAnchor: [9, 9],
        });
    }

    /**
     * popupFor builds a pin's popup from its card: "Stop <n>", the label and
     * one line per date. Elements filled with textContent, never an HTML
     * string, so a name from the API can never run as markup (XSS).
     * @param {HTMLElement} card the .concert-card <li>
     * @param {number} number card number, the same as on the pin
     * @returns {HTMLDivElement}
     */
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

    /**
     * hideLabelUnderPopup keeps a pin's hover label out of sight while the
     * pin's popup is open: both sit just above the pin, and the label would
     * peek out from behind the popup (step 16, Kostis). The label is made
     * see-through (opacity 0) instead of closed, so it stays hidden even if
     * the mouse leaves the pin and comes back while the popup is open. It
     * gets Leaflet's default tooltip opacity, 0.9, back when the popup closes.
     * @param {L.Marker} marker a pin with its popup and label already bound
     */
    function hideLabelUnderPopup(marker) {
        marker.on("popupopen", () => marker.getTooltip().setOpacity(0));
        marker.on("popupclose", () => marker.getTooltip().setOpacity(0.9));
    }

    /**
     * legendRow builds one legend row: a chip in the leg's colour, then
     * "<n>. <From> → <To>" (notes.md). Elements filled with textContent,
     * never an HTML string, so a place name from the API can never run as
     * markup (XSS).
     * @param {number} number leg number, 1-based (leg i is row i + 1)
     * @param {string} colour leg colour from PALETTE
     * @param {string} from place where the leg starts, e.g. "Manchester"
     * @param {string} to place where the leg ends, e.g. "Aarhus"
     * @returns {HTMLLIElement}
     */
    function legendRow(number, colour, from, to) {
        const row = document.createElement("li");
        const chip = document.createElement("span");
        chip.className = "leg-chip";
        chip.style.background = colour;
        row.appendChild(chip);
        const text = document.createElement("span");
        text.textContent = number + ". " + from + " → " + to;
        row.appendChild(text);
        return row;
    }

    /**
     * locate asks /api/geocode for one catalogue key. It never throws: any
     * non-2xx answer or network error becomes null, so one bad location
     * cannot stop the others.
     * @param {string} key location key, e.g. "new_york-usa"
     * @returns {Promise<{location: string, label: string, lat: number, lon: number} | null>}
     */
    async function locate(key) {
        try {
            const response = await fetch(ENDPOINT + "?location=" + encodeURIComponent(key));
            if (!response.ok) return null;
            return await response.json();
        } catch (err) {
            return null;
        }
    }

    // ---- path ----

    /**
     * tourStops returns the location key of every concert in tour order:
     * index n-1 holds stop n. The server's tourOrder numbers the stops
     * 1…N with no gaps, so each key goes straight to its slot, no sort.
     * data-stop is a string, hence Number().
     * @returns {string[]}
     */
    function tourStops() {
        const stops = [];
        for (const card of cards) {
            const key = card.dataset.location;
            for (const time of card.querySelectorAll("time")) {
                stops[Number(time.dataset.stop) - 1] = key;
            }
        }
        return stops;
    }

    /**
     * tourLegs returns the moves between consecutive stops, in tour order.
     * Stops without coordinates are dropped first, so the path stays
     * connected around a location that was not found (notes.md, M7). A
     * stop at the same place as the one before is not a move: no leg.
     * @param {Map<string, {lat: number, lon: number}>} places coordinates by key
     * @returns {{from: string, to: string}[]} location keys
     */
    function tourLegs(places) {
        const path = tourStops().filter(key => places.has(key));
        const legs = [];
        for (let i = 1; i < path.length; i++) {
            if (path[i] !== path[i - 1]) {
                legs.push({ from: path[i - 1], to: path[i] });
            }
        }
        return legs;
    }

    /**
     * unwrapPath returns the points of the path in tour order: the first
     * leg's start, then every leg's end. Leaflet draws a line straight in
     * longitude, so each point's lon is shifted by ±360 (the same place on
     * the next world copy) until it is within 180° of the point before it;
     * every leg then takes the short way, e.g. across the Pacific (M4).
     * `while`, not `if`: the path can drift past ±180, so one shift may
     * not be enough.
     * @param {Map<string, {lat: number, lon: number}>} places coordinates by key
     * @param {{from: string, to: string}[]} legs from tourLegs
     * @returns {{key: string, lat: number, lon: number}[]}
     */
    function unwrapPath(places, legs) {
        if (legs.length === 0) {
            return [];
        }
        const keys = [legs[0].from];
        for (const leg of legs) {
            keys.push(leg.to);
        }
        const points = [];
        for (const key of keys) {
            const place = places.get(key);
            let lon = place.lon;
            const lat = place.lat;

            if (points.length > 0) {
                const prev = points[points.length - 1].lon;
                while (lon - prev > 180) {
                    lon -= 360;
                }
                while (lon - prev < -180) {
                    lon += 360;
                }
            }
            points.push({ key: key, lat: lat, lon: lon });
        }
        return points;
    }

    // ---- card click ----

    /**
     * goToStop shows one pin from its card: it scrolls the page so the map
     * is in the middle of the screen, flies the map to the pin at zoom 8
     * (notes.md) and, once the flight has landed ("moveend"), opens the
     * pin's popup. Opening it earlier would let the popup's own auto-pan
     * fight the flight. The "moveend" listener is added before flyTo, so it
     * is already waiting when the move ends.
     * @param {L.Marker} marker the card's pin
     */
    function goToStop(marker) {
        const element = map.getContainer();
        element.scrollIntoView({ block: "center" });
        map.once("moveend", () => marker.openPopup());
        map.flyTo(marker.getLatLng(), 8);
    }

    /**
     * makeClickable turns a card whose pin exists into a button for that
     * pin (notes.md): tabindex 0 puts it in the Tab order, role="button"
     * makes screen readers announce it as a button, and a click or
     * Enter/Space calls goToStop. Space would also scroll the page, so its
     * default action is prevented. Only cards with a pin get this, so no
     * card is a button that does nothing; without JS the cards stay plain.
     * @param {HTMLElement} card the .concert-card <li>
     * @param {L.Marker} marker the card's pin
     */
    function makeClickable(card, marker) {
        card.tabIndex = 0;
        card.setAttribute("role", "button");
        card.addEventListener("click", () => goToStop(marker));
        card.addEventListener("keydown", (event) => {
            if (event.key === "Enter" || event.key === " ") {
                event.preventDefault();
                goToStop(marker);
            }
        });
    }

    // ---- all cards ----

    /**
     * placeAll fetches the cards one at a time (one request in flight, the
     * geocoder's rate limit), drops a numbered pin for each found location,
     * makes that card a button for its pin, remembers its coordinates by key
     * in places, and keeps the status line counting finished cards (placed
     * or not found). When every card is done, it moves the pins onto the
     * unwrapped path, draws each leg with its arrow and legend row, and fits
     * the view to the pins.
     * @returns {Promise<void>}
     */
    async function placeAll() {
        const total = cards.length;
        const notFound = [];
        let done = 0;
        const places = new Map();
        const markers = new Map();

        for (const card of cards) {
            const key = card.dataset.location;
            const label = card.querySelector("h3").textContent;
            const place = await locate(key);
            if (place === null) {
                notFound.push(label);
            } else {
                const marker = L.marker([place.lat, place.lon], { icon: pinIcon(done + 1) }).addTo(map);
                marker.bindPopup(popupFor(card, done + 1));

                const tip = document.createElement("span");
                tip.textContent = label;
                marker.bindTooltip(tip, { direction: "top" });
                hideLabelUnderPopup(marker);
                markers.set(key, marker);
                places.set(key, place);
                makeClickable(card, marker);
            }
            done++;
            setStatus("Placing concerts on the map… " + done + " of " + total);
        }

        const legs = tourLegs(places);
        const points = unwrapPath(places, legs);

        // Move each pin to its unwrapped point, so every leg ends on its pin
        // and not on another copy of the world 360° away (e.g. Los Angeles
        // after Nagoya). places and markers share the same keys, so get()
        // always finds a pin.
        for (const point of points) {
            const marker = markers.get(point.key);
            marker.setLatLng([point.lat, point.lon]);
        }

        const zoom = map.getZoom();
        // One leg = two lines on the same ends: a wide dark halo (.leg-halo,
        // --bg in artist.css) under the coloured line, so every leg stays
        // readable on the tiles. Leaflet stacks lines in the order they are
        // added, so the halo goes first. Leg i runs from points[i] to points[i + 1].
        for (let i = 0; i < legs.length; i++) {
            const colour = PALETTE[i % 8];
            const ends = [[points[i].lat, points[i].lon], [points[i + 1].lat, points[i + 1].lon]];
            L.polyline(ends, { className: "leg-halo", weight: 7 }).addTo(map);
            L.polyline(ends, { color: colour, weight: 3 }).addTo(map);

            // Arrow: measured on the flat map in pixels (Web Mercator), not in
            // lat/lon, so it sits on the drawn line and points along it. A zoom
            // step only doubles every pixel, so angle and place never change:
            // computed once.
            const a = map.project(ends[0], zoom);
            const b = map.project(ends[1], zoom);
            const dy = b.y - a.y;
            const dx = b.x - a.x;
            const angle = Math.atan2(dy, dx);
            const midX = (a.x + b.x) / 2;
            const midY = (a.y + b.y) / 2;
            const mid = map.unproject([midX, midY], zoom);
            L.marker(mid, { icon: arrowIcon(colour, angle), interactive: false, keyboard: false }).addTo(map);

            const from = places.get(legs[i].from).label.split(", ")[0];
            const to = places.get(legs[i].to).label.split(", ")[0];
            legend.appendChild(legendRow(i + 1, colour, from, to));
        }

        // Fit the view to every pin at its moved position, so a Pacific tour
        // is framed around the Pacific. padding keeps room for the 36 px pins
        // at the edges; maxZoom 8 stops a single pin (a box with no size)
        // from zooming to street level. No pin = an empty box = not valid:
        // the world view stays.
        const box = L.latLngBounds([]);
        for (const marker of markers.values()) {
            box.extend(marker.getLatLng());
        }

        if (box.isValid()) {
            map.fitBounds(box, { padding: [40, 40], maxZoom: 8 });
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
