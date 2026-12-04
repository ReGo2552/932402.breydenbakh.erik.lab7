(() => {
  const THEME_KEY = "lab7-theme";

  const themeToggle = document.getElementById("theme-toggle");
  const createForm = document.getElementById("create-form");
  const createSubmit = document.getElementById("create-submit");
  const createFeedback = document.getElementById("create-feedback");

  const filterForm = document.getElementById("filter-form");
  const filterReset = document.getElementById("filter-reset");
  const filterFeedback = document.getElementById("filter-feedback");
  const minPriceInput = document.getElementById("min-price");
  const maxPriceInput = document.getElementById("max-price");

  const refreshBtn = document.getElementById("refresh-btn");
  const retryBtn = document.getElementById("retry-btn");
  const emptyResetBtn = document.getElementById("empty-reset-btn");

  const catalogCount = document.getElementById("catalog-count");
  const catalogLoading = document.getElementById("catalog-loading");
  const catalogError = document.getElementById("catalog-error");
  const catalogErrorText = document.getElementById("catalog-error-text");
  const catalogEmpty = document.getElementById("catalog-empty");
  const catalogEmptyText = document.getElementById("catalog-empty-text");
  const catalogTableWrap = document.getElementById("catalog-table-wrap");
  const productsBody = document.getElementById("products-body");

  const responseMeta = document.getElementById("response-meta");
  const responseBody = document.getElementById("response-body");

  function applyTheme(theme) {
    const isDark = theme === "dark";
    if (isDark) {
      document.documentElement.setAttribute("data-theme", "dark");
    } else {
      document.documentElement.removeAttribute("data-theme");
    }
    themeToggle.setAttribute("aria-pressed", String(isDark));
    themeToggle.textContent = isDark ? "Светлая тема" : "Тёмная тема";
  }

  function initTheme() {
    const saved = localStorage.getItem(THEME_KEY);
    if (saved === "dark" || saved === "light") {
      applyTheme(saved);
      return;
    }
    applyTheme("light");
  }

  themeToggle.addEventListener("click", () => {
    const isDark = document.documentElement.getAttribute("data-theme") === "dark";
    const next = isDark ? "light" : "dark";
    localStorage.setItem(THEME_KEY, next);
    applyTheme(next);
  });

  function showFeedback(el, text, isError) {
    el.textContent = text;
    el.classList.toggle("feedback-error", Boolean(isError));
    el.hidden = !text;
  }

  function recordResponse(method, url, status, bodyText) {
    responseMeta.textContent = `${method} ${url} -> ${status}`;
    if (!bodyText) {
      responseBody.textContent = status === 204 ? "(пустое тело, 204 No Content)" : "(пустой ответ)";
      return;
    }
    try {
      const parsed = JSON.parse(bodyText);
      responseBody.textContent = JSON.stringify(parsed, null, 2);
    } catch {
      responseBody.textContent = bodyText;
    }
  }

  async function apiRequest(method, url, payload, { record = true } = {}) {
    const init = { method, headers: {} };
    if (payload !== undefined) {
      init.headers["Content-Type"] = "application/json";
      init.body = JSON.stringify(payload);
    }

    const res = await fetch(url, init);
    const text = await res.text();
    if (record) {
      recordResponse(method, url, res.status, text);
    }

    let data = null;
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = null;
      }
    }

    return { ok: res.ok, status: res.status, data, raw: text };
  }

  function buildProductsUrl() {
    const params = new URLSearchParams();
    const minRaw = minPriceInput.value.trim();
    const maxRaw = maxPriceInput.value.trim();
    if (minRaw !== "") params.set("minPrice", minRaw);
    if (maxRaw !== "") params.set("maxPrice", maxRaw);
    const qs = params.toString();
    return qs ? `/api/products?${qs}` : "/api/products";
  }

  function hasActiveFilter() {
    return minPriceInput.value.trim() !== "" || maxPriceInput.value.trim() !== "";
  }

  function setCatalogView(view) {
    catalogLoading.hidden = view !== "loading";
    catalogError.hidden = view !== "error";
    catalogEmpty.hidden = view !== "empty";
    catalogTableWrap.hidden = view !== "table";
  }

  function createRow(product) {
    const tr = document.createElement("tr");

    const idCell = document.createElement("td");
    idCell.dataset.label = "ID";
    idCell.className = "cell-num";
    idCell.textContent = String(product.id);

    const nameCell = document.createElement("td");
    nameCell.dataset.label = "Название";
    nameCell.textContent = product.name;

    const priceCell = document.createElement("td");
    priceCell.dataset.label = "Цена";
    priceCell.className = "cell-num";
    priceCell.textContent = String(product.price);

    const stockCell = document.createElement("td");
    stockCell.dataset.label = "Остаток (PATCH)";

    const stockForm = document.createElement("form");
    stockForm.className = "stock-form";
    stockForm.noValidate = true;

    const stockInput = document.createElement("input");
    stockInput.type = "number";
    stockInput.step = "1";
    stockInput.value = String(product.stock);
    stockInput.className = "stock-input";
    stockInput.setAttribute("aria-label", `Остаток для товара ${product.name}`);

    const saveBtn = document.createElement("button");
    saveBtn.type = "submit";
    saveBtn.className = "btn btn-secondary";
    saveBtn.textContent = "Сохранить";

    stockForm.addEventListener("submit", async (e) => {
      e.preventDefault();
      saveBtn.disabled = true;
      showFeedback(filterFeedback, "", false);

      const raw = stockInput.value.trim();
      const body = raw === "" ? {} : { stock: Number(raw) };

      try {
        const res = await apiRequest("PATCH", `/api/products/${product.id}`, body);
        if (!res.ok) {
          const msg = res.data?.error || `Ошибка обновления (${res.status})`;
          showFeedback(createFeedback, `PATCH /api/products/${product.id}: ${msg}`, true);
        } else {
          stockInput.value = String(res.data.stock);
          showFeedback(createFeedback, `Остаток товара #${product.id} обновлён до ${res.data.stock}.`, false);
        }
      } catch (err) {
        showFeedback(createFeedback, `Сетевая ошибка при PATCH: ${err.message}`, true);
      } finally {
        saveBtn.disabled = false;
      }
    });

    stockForm.append(stockInput, saveBtn);
    stockCell.append(stockForm);

    const deleteCell = document.createElement("td");
    deleteCell.dataset.label = "Удаление (DELETE)";

    const deleteBtn = document.createElement("button");
    deleteBtn.type = "button";
    deleteBtn.className = "btn btn-danger";
    deleteBtn.textContent = "Удалить";
    deleteBtn.setAttribute("aria-label", `Удалить товар ${product.name}`);

    deleteBtn.addEventListener("click", async () => {
      deleteBtn.disabled = true;
      try {
        const res = await apiRequest("DELETE", `/api/products/${product.id}`);
        if (!res.ok) {
          const msg = res.data?.error || `Ошибка удаления (${res.status})`;
          showFeedback(createFeedback, `DELETE /api/products/${product.id}: ${msg}`, true);
          deleteBtn.disabled = false;
          return;
        }
        showFeedback(createFeedback, `Товар #${product.id} удалён.`, false);
        await loadProducts({ record: false });
      } catch (err) {
        showFeedback(createFeedback, `Сетевая ошибка при DELETE: ${err.message}`, true);
        deleteBtn.disabled = false;
      }
    });

    deleteCell.append(deleteBtn);
    tr.append(idCell, nameCell, priceCell, stockCell, deleteCell);
    return tr;
  }

  async function loadProducts({ record = true } = {}) {
    setCatalogView("loading");
    catalogCount.textContent = "";
    showFeedback(filterFeedback, "", false);

    const url = buildProductsUrl();
    try {
      const res = await apiRequest("GET", url, undefined, { record });
      if (!res.ok) {
        const msg = res.data?.error || `Сервер вернул статус ${res.status}`;
        showFeedback(filterFeedback, msg, true);
        catalogErrorText.textContent = `Не удалось загрузить товары: ${msg}`;
        setCatalogView("error");
        return;
      }

      const items = Array.isArray(res.data) ? res.data : [];
      catalogCount.textContent = `Позиций: ${items.length}`;

      if (items.length === 0) {
        const filtered = hasActiveFilter();
        catalogEmptyText.textContent = filtered
          ? "По заданному диапазону цен товары не найдены. Сбросьте фильтр, чтобы увидеть все записи."
          : "В базе пока нет товаров. Добавьте первый товар через форму выше.";
        emptyResetBtn.hidden = !filtered;
        setCatalogView("empty");
        return;
      }

      productsBody.replaceChildren(...items.map(createRow));
      setCatalogView("table");
    } catch (err) {
      recordResponse("GET", url, "NETWORK_ERROR", err.message);
      catalogErrorText.textContent = `Сервер недоступен: ${err.message}. Проверьте, что Go-сервер запущен, и повторите загрузку.`;
      setCatalogView("error");
    }
  }

  createForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    createSubmit.disabled = true;
    showFeedback(createFeedback, "", false);

    const nameVal = document.getElementById("product-name").value;
    const priceRaw = document.getElementById("product-price").value.trim();
    const stockRaw = document.getElementById("product-stock").value.trim();

    const payload = { name: nameVal };
    if (priceRaw !== "") payload.price = Number(priceRaw);
    if (stockRaw !== "") payload.stock = Number(stockRaw);

    try {
      const res = await apiRequest("POST", "/api/products", payload);
      if (!res.ok) {
        const msg = res.data?.error || `Ошибка создания (${res.status})`;
        showFeedback(createFeedback, `Сервер вернул ${res.status}: ${msg}`, true);
        return;
      }
      createForm.reset();
      showFeedback(createFeedback, `Создан товар #${res.data.id} (${res.data.name}).`, false);
      await loadProducts({ record: false });
    } catch (err) {
      showFeedback(createFeedback, `Сетевая ошибка при POST: ${err.message}`, true);
    } finally {
      createSubmit.disabled = false;
    }
  });

  filterForm.addEventListener("submit", (e) => {
    e.preventDefault();
    loadProducts();
  });

  function resetFiltersAndLoad() {
    minPriceInput.value = "";
    maxPriceInput.value = "";
    showFeedback(filterFeedback, "", false);
    loadProducts();
  }

  filterReset.addEventListener("click", resetFiltersAndLoad);
  emptyResetBtn.addEventListener("click", resetFiltersAndLoad);
  refreshBtn.addEventListener("click", loadProducts);
  retryBtn.addEventListener("click", loadProducts);

  initTheme();
  loadProducts();
})();
