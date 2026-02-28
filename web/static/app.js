document.addEventListener("DOMContentLoaded", () => {
    const shortenForm = document.getElementById("shorten-form");
    const analyticsForm = document.getElementById("analytics-form");

    // --- Сокращение ссылки ---
    shortenForm.addEventListener("submit", async (e) => {
        e.preventDefault();

        const url = document.getElementById("url").value.trim();
        const customAlias = document.getElementById("custom-alias").value.trim();

        hideEl("result");
        hideEl("error");

        try {
            const body = { url };
            if (customAlias) {
                body.custom_alias = customAlias;
            }

            const resp = await fetch("/shorten", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(body),
            });

            const data = await resp.json();

            if (!resp.ok) {
                showError("error", data.error || "Произошла ошибка");
                return;
            }

            const shortUrlEl = document.getElementById("short-url");
            shortUrlEl.href = data.short_url;
            shortUrlEl.textContent = data.short_url;
            showEl("result");

            // Автоматически заполняем поле аналитики.
            document.getElementById("analytics-code").value = data.short_code;
        } catch (err) {
            showError("error", "Ошибка сети. Попробуйте ещё раз.");
        }
    });

    // --- Копирование ---
    document.getElementById("copy-btn").addEventListener("click", () => {
        const url = document.getElementById("short-url").textContent;
        navigator.clipboard.writeText(url).then(() => {
            const btn = document.getElementById("copy-btn");
            btn.textContent = "Скопировано!";
            setTimeout(() => (btn.textContent = "Копировать"), 1500);
        });
    });

    // --- Аналитика ---
    analyticsForm.addEventListener("submit", async (e) => {
        e.preventDefault();

        const code = document.getElementById("analytics-code").value.trim();
        if (!code) return;

        hideEl("analytics-result");
        hideEl("analytics-error");

        try {
            const resp = await fetch(`/analytics/${encodeURIComponent(code)}`);
            const data = await resp.json();

            if (!resp.ok) {
                showError("analytics-error", data.error || "Произошла ошибка");
                return;
            }

            renderAnalytics(data);
            showEl("analytics-result");
        } catch (err) {
            showError("analytics-error", "Ошибка сети. Попробуйте ещё раз.");
        }
    });

    function renderAnalytics(data) {
        document.getElementById("analytics-title").textContent = data.link.short_code;
        document.getElementById("analytics-original-url").textContent = data.link.original_url;
        document.getElementById("total-clicks").textContent = data.total_clicks;

        fillTable("daily-table", "daily-empty", data.daily, (row) => [row.date, row.count]);
        fillTable("monthly-table", "monthly-empty", data.monthly, (row) => [row.month, row.count]);
        fillTable("ua-table", "ua-empty", data.user_agents, (row) => [truncateUA(row.user_agent), row.count]);
    }

    function fillTable(tableId, emptyId, rows, mapper) {
        const tbody = document.querySelector(`#${tableId} tbody`);
        tbody.innerHTML = "";

        if (!rows || rows.length === 0) {
            document.getElementById(tableId).classList.add("hidden");
            showEl(emptyId);
            return;
        }

        document.getElementById(tableId).classList.remove("hidden");
        hideEl(emptyId);

        rows.forEach((row) => {
            const tr = document.createElement("tr");
            const cells = mapper(row);
            cells.forEach((val) => {
                const td = document.createElement("td");
                td.textContent = val;
                tr.appendChild(td);
            });
            tbody.appendChild(tr);
        });
    }

    function truncateUA(ua) {
        if (!ua) return "(пусто)";
        return ua.length > 80 ? ua.substring(0, 77) + "..." : ua;
    }

    function showEl(id) {
        document.getElementById(id).classList.remove("hidden");
    }

    function hideEl(id) {
        document.getElementById(id).classList.add("hidden");
    }

    function showError(id, message) {
        const el = document.getElementById(id);
        el.textContent = message;
        el.classList.remove("hidden");
    }
});
