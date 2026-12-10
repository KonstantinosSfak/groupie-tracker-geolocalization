// Filter dialog behaviour for the home page.
//
// The server owns results. This script only manages the dialog, keeps the
// slider readouts honest, and decides which slider bounds are submitted. With
// JavaScript disabled the dialog markup still submits through the ordinary
// form, so nothing here is required for search to work.

(function () {
    "use strict";

    const scrim = document.getElementById("scrim");
    const openButton = document.getElementById("openfilters");
    if (!scrim || !openButton) return;

    const dialog = scrim.querySelector(".modal");
    const closeButton = document.getElementById("closefilters");
    const cancelButton = document.getElementById("cancelfilters");
    const locationSearch = document.getElementById("locsearch");
    const locationList = document.getElementById("loclist");

    const ranges = [
        { min: "formed-min", max: "formed-max", low: "formed-lo", high: "formed-hi", fill: "formed-fill" },
        { min: "album-min", max: "album-max", low: "album-lo", high: "album-hi", fill: "album-fill" },
    ];

    /**
     * checkboxes lists every filter checkbox in the dialog.
     * @returns {HTMLInputElement[]}
     */
    const checkboxes = () =>
        Array.from(scrim.querySelectorAll('input[type="checkbox"]'));

    /**
     * sliders lists every range slider (both handles of each range).
     * @returns {HTMLInputElement[]}
     */
    const sliders = () =>
        ranges
            .flatMap((range) => [range.min, range.max])
            .map((id) => document.getElementById(id))
            .filter(Boolean);

    // ---- slider readouts and submission state ----

    /**
     * updateSubmissionState: a handle resting on its full-catalogue limit means
     * "no bound", so its name is removed and the browser leaves it out of the
     * query string.
     * @param {HTMLInputElement} slider
     */
    function updateSubmissionState(slider) {
        const name = slider.dataset.queryName;
        if (!name) return;
        const value = Number(slider.value);
        const atLimit =
            slider.id.endsWith("-min")
                ? value <= Number(slider.min)
                : value >= Number(slider.max);
        if (atLimit) {
            slider.removeAttribute("name");
        } else {
            slider.setAttribute("name", name);
        }
    }

    /**
     * clamp: the two handles share a track, so one must never pass the other.
     * The handle that did not move is pulled along.
     * @param {{min: string, max: string}} range ids of the two sliders
     * @param {HTMLInputElement} moved the slider the visitor moved
     */
    function clamp(range, moved) {
        const min = document.getElementById(range.min);
        const max = document.getElementById(range.max);
        if (!min || !max) return;
        if (Number(min.value) > Number(max.value)) {
            if (moved === min) {
                max.value = min.value;
            } else {
                min.value = max.value;
            }
        }
    }

    /**
     * paintRange updates one range's readouts, fill and submission state.
     * @param {{min: string, max: string, low: string, high: string, fill: string}} range element ids
     */
    function paintRange(range) {
        const min = document.getElementById(range.min);
        const max = document.getElementById(range.max);
        const low = document.getElementById(range.low);
        const high = document.getElementById(range.high);
        if (!min || !max) return;
        if (low) low.textContent = min.value;
        if (high) high.textContent = max.value;
        paintFill(range, min, max);
        updateSubmissionState(min);
        updateSubmissionState(max);
    }

    /**
     * paintFill: the highlighted part of the shared track runs between the two
     * handles.
     * @param {{fill: string}} range
     * @param {HTMLInputElement} min
     * @param {HTMLInputElement} max
     */
    function paintFill(range, min, max) {
        const fill = document.getElementById(range.fill);
        if (!fill) return;
        const lowest = Number(min.min);
        const span = Number(min.max) - lowest || 1;
        fill.style.left = ((Number(min.value) - lowest) / span) * 100 + "%";
        fill.style.width = ((Number(max.value) - Number(min.value)) / span) * 100 + "%";
    }

    /**
     * paintAll repaints every range and the active-filter count.
     */
    function paintAll() {
        ranges.forEach(paintRange);
        paintActiveCount();
    }

    // ---- active filter count ----

    /**
     * activeCount counts the filters in use: each range moved off its limits
     * counts once, plus each checked box.
     * @returns {number}
     */
    function activeCount() {
        let count = 0;
        ranges.forEach((range) => {
            const min = document.getElementById(range.min);
            const max = document.getElementById(range.max);
            if (!min || !max) return;
            if (Number(min.value) > Number(min.min) || Number(max.value) < Number(max.max)) {
                count += 1;
            }
        });
        count += checkboxes().filter((box) => box.checked).length;
        return count;
    }

    /**
     * paintActiveCount: the button carries the count so the visitor knows
     * something is applied without opening the dialog.
     */
    function paintActiveCount() {
        const count = activeCount();
        openButton.textContent = "Filters";
        openButton.classList.toggle("on", count > 0);
        if (count > 0) {
            const badge = document.createElement("span");
            badge.className = "badge";
            badge.textContent = count;
            badge.setAttribute("aria-label", count + " active");
            openButton.appendChild(badge);
        }
    }

    // ---- dialog ----

    // What the dialog looked like when it opened, so Cancel can undo edits
    // without discarding what the server already applied.
    let snapshot = null;

    /**
     * takeSnapshot records the dialog's state when it opens, for Cancel.
     */
    function takeSnapshot() {
        snapshot = {
            sliders: sliders().map((slider) => [slider.id, slider.value]),
            checked: checkboxes().map((box) => [box, box.checked]),
        };
    }

    /**
     * restoreSnapshot puts the dialog back as it was when it opened.
     */
    function restoreSnapshot() {
        if (!snapshot) return;
        snapshot.sliders.forEach(([id, value]) => {
            const slider = document.getElementById(id);
            if (slider) slider.value = value;
        });
        snapshot.checked.forEach(([box, wasChecked]) => {
            box.checked = wasChecked;
        });
        paintAll();
    }

    /**
     * focusable lists the visible, enabled elements inside the dialog that Tab
     * can reach.
     * @returns {HTMLElement[]}
     */
    function focusable() {
        return Array.from(
            dialog.querySelectorAll(
                'a[href], button, input, select, [tabindex]:not([tabindex="-1"])'
            )
        ).filter((element) => !element.hasAttribute("disabled") && element.offsetParent !== null);
    }

    /**
     * openDialog shows the dialog, locks page scrolling and moves focus inside.
     */
    function openDialog() {
        takeSnapshot();
        scrim.hidden = false;
        openButton.setAttribute("aria-expanded", "true");
        document.body.style.overflow = "hidden";
        const first = closeButton || focusable()[0];
        if (first) first.focus();
    }

    /**
     * closeDialog hides the dialog and returns focus to the Filters button.
     * @param {boolean} restore true to undo edits made since it opened
     */
    function closeDialog(restore) {
        if (restore) restoreSnapshot();
        scrim.hidden = true;
        openButton.setAttribute("aria-expanded", "false");
        document.body.style.overflow = "";
        openButton.focus();
    }

    /**
     * trapFocus: Tab cycles inside the dialog instead of escaping to the page
     * behind it.
     * @param {KeyboardEvent} event
     */
    function trapFocus(event) {
        if (event.key !== "Tab") return;
        const elements = focusable();
        if (elements.length === 0) return;
        const first = elements[0];
        const last = elements[elements.length - 1];
        if (event.shiftKey && document.activeElement === first) {
            event.preventDefault();
            last.focus();
        } else if (!event.shiftKey && document.activeElement === last) {
            event.preventDefault();
            first.focus();
        }
    }

    // ---- location narrowing ----

    /**
     * narrowLocations: this input never reaches the server; it only hides
     * options that cannot match what the visitor is typing.
     */
    function narrowLocations() {
        if (!locationList || !locationSearch) return;
        const query = locationSearch.value.trim().toLowerCase();
        locationList.querySelectorAll("label").forEach((label) => {
            const text = label.textContent.toLowerCase();
            const value = (label.querySelector("input") || {}).value || "";
            const matches = text.includes(query) || value.toLowerCase().includes(query);
            label.hidden = !matches;
        });
    }

    // ---- wiring ----

    openButton.setAttribute("aria-expanded", "false");
    openButton.addEventListener("click", openDialog);

    if (closeButton) closeButton.addEventListener("click", () => closeDialog(true));
    if (cancelButton) cancelButton.addEventListener("click", () => closeDialog(true));

    scrim.addEventListener("click", (event) => {
        if (event.target === scrim) closeDialog(true);
    });

    document.addEventListener("keydown", (event) => {
        if (scrim.hidden) return;
        if (event.key === "Escape") {
            event.preventDefault();
            closeDialog(true);
            return;
        }
        trapFocus(event);
    });

    ranges.forEach((range) => {
        [range.min, range.max].forEach((id) => {
            const slider = document.getElementById(id);
            if (!slider) return;
            slider.addEventListener("input", () => {
                clamp(range, slider);
                paintRange(range);
                paintActiveCount();
            });
        });
    });

    checkboxes().forEach((box) => box.addEventListener("change", paintActiveCount));

    if (locationSearch) {
        locationSearch.addEventListener("input", narrowLocations);
        // The narrowing input is a browser convenience; make sure pressing
        // Enter in it does not submit a half-finished filter selection.
        locationSearch.addEventListener("keydown", (event) => {
            if (event.key === "Enter") event.preventDefault();
        });
    }

    paintAll();
})();