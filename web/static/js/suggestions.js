// Search suggestions for the home page.
//
// Suggestions are a convenience layer over an ordinary GET form. If this
// script never runs, or the endpoint fails, the search field still submits
// and the server still answers — nothing here is required to search.

(function () {
    "use strict";

    const input = document.getElementById("q");
    const panel = document.getElementById("suggest");
    const form = document.getElementById("search-form");
    const clearButton = document.getElementById("clear");
    if (!input || !panel || !form) return;

    const ENDPOINT = "/api/search/suggestions";
    const MIN_LENGTH = 2;
    const DEBOUNCE_MS = 150;

    let timer = null;
    let controller = null;
    let requestId = 0;
    let options = [];
    let activeIndex = -1;

    // ---- panel ----

    /**
     * closePanel empties and hides the suggestions and resets the ARIA state.
     */
    function closePanel() {
        panel.hidden = true;
        panel.innerHTML = "";
        options = [];
        activeIndex = -1;
        input.setAttribute("aria-expanded", "false");
        input.removeAttribute("aria-activedescendant");
    }

    /**
     * render draws one option button per suggestion (textContent only), or
     * closes the panel when there are none.
     * @param {{label: string, category: string}[]} suggestions
     */
    function render(suggestions) {
        panel.innerHTML = "";
        options = [];
        activeIndex = -1;

        if (suggestions.length === 0) {
            closePanel();
            return;
        }

        suggestions.forEach((suggestion, index) => {
            const option = document.createElement("button");
            option.type = "button";
            option.className = "suggestion";
            option.id = "suggestion-" + index;
            option.setAttribute("role", "option");
            option.setAttribute("aria-selected", "false");

            const label = document.createElement("span");
            label.className = "suggestion-label";
            label.textContent = suggestion.label;

            const category = document.createElement("span");
            category.className = "suggestion-category";
            category.textContent = suggestion.category;

            option.append(label, category);
            option.addEventListener("click", () => choose(index));
            // Keep the pointer from stealing focus before the click lands.
            option.addEventListener("mousedown", (event) => event.preventDefault());

            panel.appendChild(option);
            options.push(option);
        });

        panel.hidden = false;
        input.setAttribute("aria-expanded", "true");
    }

    /**
     * highlight marks one option as active for keyboard navigation; the index
     * wraps around at both ends.
     * @param {number} index
     */
    function highlight(index) {
        if (options.length === 0) return;
        if (activeIndex > -1) {
            options[activeIndex].classList.remove("active");
            options[activeIndex].setAttribute("aria-selected", "false");
        }
        activeIndex = (index + options.length) % options.length;
        const option = options[activeIndex];
        option.classList.add("active");
        option.setAttribute("aria-selected", "true");
        option.scrollIntoView({ block: "nearest" });
        input.setAttribute("aria-activedescendant", option.id);
    }

    /**
     * choose: choosing a suggestion searches for it with the filters the
     * visitor already has open, which is why it submits the form rather than
     * navigating on its own.
     * @param {number} index
     */
    function choose(index) {
        const option = options[index];
        if (!option) return;
        const label = option.querySelector(".suggestion-label");
        input.value = label ? label.textContent : "";
        closePanel();
        if (typeof form.requestSubmit === "function") {
            form.requestSubmit();
        } else {
            form.submit();
        }
    }

    // ---- fetching ----

    /**
     * fetchSuggestions asks the server for suggestions. Only the newest query
     * is shown: older requests are aborted and late answers ignored.
     * @param {string} query
     */
    function fetchSuggestions(query) {
        // Abandon anything still in flight: only the newest query matters.
        if (controller) controller.abort();
        controller = new AbortController();

        const id = ++requestId;
        fetch(ENDPOINT + "?q=" + encodeURIComponent(query), {
            signal: controller.signal,
            headers: { Accept: "application/json" },
        })
            .then((response) => (response.ok ? response.json() : []))
            .then((suggestions) => {
                // A slower earlier response must never overwrite a newer one.
                if (id !== requestId) return;
                render(Array.isArray(suggestions) ? suggestions : []);
            })
            .catch(() => {
                // An aborted or failed request leaves the field usable; the
                // visitor can still press Enter and search normally.
                if (id === requestId) closePanel();
            });
    }

    /**
     * scheduleFetch waits DEBOUNCE_MS after the last keystroke before
     * fetching; queries shorter than MIN_LENGTH close the panel instead.
     */
    function scheduleFetch() {
        window.clearTimeout(timer);
        const query = input.value.trim();
        if (clearButton) clearButton.hidden = query === "";
        if (query.length < MIN_LENGTH) {
            if (controller) controller.abort();
            closePanel();
            return;
        }
        timer = window.setTimeout(() => fetchSuggestions(query), DEBOUNCE_MS);
    }

    // ---- wiring ----

    input.setAttribute("aria-expanded", "false");
    input.addEventListener("input", scheduleFetch);

    input.addEventListener("keydown", (event) => {
        if (event.key === "ArrowDown" && !panel.hidden) {
            event.preventDefault();
            highlight(activeIndex + 1);
        } else if (event.key === "ArrowUp" && !panel.hidden) {
            event.preventDefault();
            highlight(activeIndex - 1);
        } else if (event.key === "Enter" && activeIndex > -1) {
            // Enter with a highlighted option picks it; Enter with nothing
            // highlighted submits whatever the visitor typed.
            event.preventDefault();
            choose(activeIndex);
        } else if (event.key === "Escape" && !panel.hidden) {
            event.preventDefault();
            closePanel();
        }
    });

    input.addEventListener("blur", () => {
        // Deferred so a click on an option is processed first.
        window.setTimeout(closePanel, 120);
    });

    document.addEventListener("click", (event) => {
        if (!panel.contains(event.target) && event.target !== input) closePanel();
    });

    if (clearButton) {
        clearButton.hidden = input.value.trim() === "";
        clearButton.addEventListener("click", () => {
            input.value = "";
            clearButton.hidden = true;
            closePanel();
            input.focus();
        });
    }
})();