(() => {
  let CARDS = [];
  const tokenKey = "cardvault_token";
  let token = localStorage.getItem(tokenKey) || "";
  let authMode = "login";
  let activeFilter = "All";
  let activeId = "flag-of-spades";
  let hoveredId = null;
  let flipped = false;
  let toastTimer;
  let activeUsername = "";
  let vaultEntries = [];

  const $ = (selector) => document.querySelector(selector);
  const dialog = $("#auth-dialog");

  async function api(path, options = {}) {
    const headers = { ...(options.headers || {}) };
    if (options.body) headers["Content-Type"] = "application/json";
    if (token) headers.Authorization = `Bearer ${token}`;
    const response = await fetch(path, { ...options, headers });
    if (!response.ok) {
      const message = (await response.text()).trim();
      if (response.status === 401 && token) signOut();
      throw new Error(message || `Request failed (${response.status})`);
    }
    return response;
  }

  function money(value) {
    return new Intl.NumberFormat("en-US", { style: "currency", currency: "USD", maximumFractionDigits: 0 }).format(value);
  }

  function notify(message) {
    const node = $("#toast");
    node.textContent = message;
    node.classList.add("show");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => node.classList.remove("show"), 3000);
  }

  async function loadVault() {
    if (!token) {
      vaultEntries = [];
      renderVault();
      return;
    }
    vaultEntries = await (await api("/collection")).json();
    renderVault();
  }

  function renderVault() {
    $("#vault-count").textContent = vaultEntries.length;
    $("#drawer-count").textContent = vaultEntries.length ? `${vaultEntries.length} addition${vaultEntries.length === 1 ? "" : "s"} in this vault` : "No cards added yet.";
    const body = $("#drawer-body");
    if (!vaultEntries.length) {
      body.innerHTML = '<p class="drawer-empty">Choose a card and add a preview or full edition.</p>';
      return;
    }
    body.innerHTML = vaultEntries.slice().reverse().map((entry) => {
      const card = CARDS.find((item) => item.id === entry.listing_id);
      if (!card) return "";
      return `<div class="drawer-item">
        <div class="drawer-thumb"><img src="${card.image}" alt=""></div>
        <div><div class="drawer-item-title">${card.name}</div><div class="drawer-item-meta mono">${card.code} · ${entry.is_preview ? "Preview" : "Full edition"}</div></div>
      </div>`;
    }).join("");
  }

  function signOut() {
    token = "";
    activeUsername = "";
    vaultEntries = [];
    localStorage.removeItem(tokenKey);
    $("#account-chip").classList.add("hidden");
    $("#signout").classList.add("hidden");
    $("#auth-open").classList.remove("hidden");
    renderVault();
  }

  async function syncAccount() {
    if (!token) return;
    try {
      const user = await (await api("/me")).json();
      activeUsername = user.username;
      $("#account-name").textContent = user.username;
      $("#bankroll").textContent = money(user.bankroll);
      $("#account-chip").classList.remove("hidden");
      $("#signout").classList.remove("hidden");
      $("#auth-open").classList.add("hidden");
      await loadVault();
      renderCaption();
    } catch (_) {
      signOut();
    }
  }

  function visibleCards() {
    return activeFilter === "All" ? CARDS : CARDS.filter((card) => card.rarity === activeFilter);
  }

  function fanOrder(visible) {
    const activeIndex = visible.findIndex((card) => card.id === activeId);
    if (activeIndex < 0) return visible;
    const center = Math.floor(visible.length / 2);
    const remaining = visible.filter((card) => card.id !== activeId);
    let next = 0;
    return visible.map((_, index) => index === center ? visible[activeIndex] : remaining[next++]);
  }

  function computeTransforms() {
    const stage = $("#fan-stage");
    const visible = fanOrder(visibleCards());
    const slots = Array.from(stage.querySelectorAll(".fan-slot"));
    const count = visible.length;
    const middle = (count - 1) / 2;
    const mobile = window.innerWidth <= 720;
    const span = mobile ? Math.min(window.innerWidth - 138, 250) : Math.min(window.innerWidth - 280, 1300);
    const spacing = count > 1 ? Math.min(mobile ? 46 : 180, span / (count - 1)) : 0;
    const angle = count > 1 ? (mobile ? 16 : 18) : 0;

    visible.forEach((card, position) => {
      const element = slots.find((slot) => slot.dataset.id === card.id);
      if (!element) return;
      const relative = count > 1 ? (position - middle) / middle : 0;
      const x = (position - middle) * spacing;
      const y = relative * relative * (mobile ? 18 : 26);
      const active = card.id === activeId;
      const hovered = card.id === hoveredId && !active;
      if (active) {
        element.style.transform = `translate(${x}px, -14px) rotate(0deg) scale(1.12)`;
        element.style.zIndex = "20";
        element.style.opacity = "1";
        element.style.filter = "brightness(1)";
        element.classList.add("active");
        element.classList.toggle("flipped", flipped);
      } else {
        element.style.transform = `translate(${x}px, ${y + (hovered ? -10 : 0)}px) rotate(${relative * angle}deg)`;
        element.style.zIndex = hovered ? "15" : String(10 - Math.round(Math.abs(position - middle)));
        element.style.opacity = hovered ? "0.9" : "0.62";
        element.style.filter = hovered ? "brightness(.95)" : "brightness(.8)";
        element.classList.remove("active", "flipped");
      }
    });
  }

  function cardSlot(card) {
    return `<div class="fan-slot" data-id="${card.id}" role="button" tabindex="0" aria-label="Select ${card.name}">
      <div class="fan-card">
        <div class="card-face card-front"><img src="${card.image}" alt="${card.name}" loading="lazy"></div>
        <div class="card-face card-back"><div class="verso-inner">
          <div class="verso-code mono">${card.code}</div><p class="verso-note">${card.back}</p>
          <div class="verso-meta">${card.run}<br>${card.stock}</div>
        </div></div>
      </div>
    </div>`;
  }

  function renderFan() {
    const visible = visibleCards();
    const stage = $("#fan-stage");
    if (!visible.length) {
      stage.innerHTML = "";
      renderCaption();
      return;
    }
    if (!visible.some((card) => card.id === activeId)) {
      activeId = visible[Math.floor(visible.length / 2)].id;
      flipped = false;
    }
    stage.innerHTML = visible.map(cardSlot).join("");
    stage.querySelectorAll(".fan-slot").forEach((slot) => {
      slot.addEventListener("mouseenter", () => { hoveredId = slot.dataset.id; computeTransforms(); });
      slot.addEventListener("mouseleave", () => { hoveredId = null; computeTransforms(); });
      slot.addEventListener("click", () => selectCard(slot.dataset.id));
      slot.addEventListener("keydown", (event) => {
        if (event.key === "Enter" || event.key === " ") { event.preventDefault(); selectCard(slot.dataset.id); }
      });
    });
    computeTransforms();
    renderCaption();
  }

  function getActiveCard() { return CARDS.find((card) => card.id === activeId) || null; }

  function renderCaption() {
    const card = getActiveCard();
    if (!card) {
      $("#caption-meta").textContent = "";
      $("#caption-title").textContent = "Loading collection";
      $("#caption-desc").textContent = "";
      $("#listing-binding").textContent = "";
      $("#preview").disabled = true;
      $("#acquire").disabled = true;
      return;
    }
    $("#caption-meta").textContent = `${card.code} · ${card.rarity} · ${card.run}`;
    $("#caption-title").textContent = card.name;
    $("#caption-desc").textContent = card.description;
    $("#flip").textContent = flipped ? "Show front" : "Turn card";
    $("#listing-binding").textContent = `Full edition · ${money(card.price)}`;
    $("#acquire").textContent = `Acquire · ${money(card.price)}`;
    $("#acquire").disabled = false;
    $("#preview").disabled = false;
  }

  function selectCard(id) {
    if (activeId === id) flipped = !flipped;
    else { activeId = id; flipped = false; }
    computeTransforms();
    renderCaption();
  }

  function step(direction) {
    const visible = visibleCards();
    if (!visible.length) return;
    const current = visible.findIndex((card) => card.id === activeId);
    activeId = visible[(current + direction + visible.length) % visible.length].id;
    flipped = false;
    computeTransforms();
    renderCaption();
  }

  async function loadListings() {
    try {
      const response = await fetch("/listings");
      if (!response.ok) throw new Error("Archive unavailable");
      CARDS = await response.json();
      if (!CARDS.some((card) => card.id === activeId)) activeId = CARDS[0]?.id || "";
      renderFan();
      renderVault();
    } catch (_) {
      $("#caption-title").textContent = "The reserve is temporarily unavailable.";
      $("#preview").disabled = true;
      $("#acquire").disabled = true;
    }
  }

  function openAuth() {
    $("#auth-error").textContent = "";
    dialog.showModal();
    setTimeout(() => $("#username").focus(), 30);
  }

  function updateAuthMode() {
    const registering = authMode === "register";
    $("#auth-title").innerHTML = registering ? "Join the <em>reserve.</em>" : "Welcome <em>back.</em>";
    $(".dialog-intro").textContent = registering ? "Create an account to keep a private vault." : "Sign in to your private collection.";
    $("#auth-submit").innerHTML = registering ? 'Create account <span>↗</span>' : 'Sign in <span>↗</span>';
    $("#auth-switch-copy").textContent = registering ? "Already a member?" : "New to the archive?";
    $("#auth-switch").textContent = registering ? "Sign in" : "Create an account";
    $("#password").autocomplete = registering ? "new-password" : "current-password";
  }

  async function addActive(preview) {
    if (!token) { openAuth(); return; }
    const card = getActiveCard();
    if (!card) return;
    const button = preview ? $("#preview") : $("#acquire");
    button.disabled = true;
    try {
      await api("/collection/add", { method: "POST", body: JSON.stringify({ listing_id: card.id, is_preview: preview }) });
      await syncAccount();
      notify(preview ? "Preview added to your vault." : "Full edition added to your vault.");
    } catch (error) {
      notify(error.message.replace(/^.*?:\s*/, ""));
    } finally {
      button.disabled = false;
    }
  }

  async function exportVault() {
    if (!token) { openAuth(); return; }
    try {
      const response = await api("/collection/export");
      const url = URL.createObjectURL(await response.blob());
      const anchor = document.createElement("a");
      anchor.href = url;
      anchor.download = "collection.zip";
      anchor.click();
      URL.revokeObjectURL(url);
      notify("Collection export downloaded.");
    } catch (error) {
      notify(error.message.replace(/^.*?:\s*/, ""));
    }
  }

  function openVault() {
    if (!token) { openAuth(); return; }
    $("#drawer").classList.add("open");
    $("#drawer").setAttribute("aria-hidden", "false");
    $("#backdrop").classList.add("open");
  }

  function closeVault() {
    $("#drawer").classList.remove("open");
    $("#drawer").setAttribute("aria-hidden", "true");
    $("#backdrop").classList.remove("open");
  }

  document.querySelectorAll(".filter-btn").forEach((button) => button.addEventListener("click", () => {
    document.querySelectorAll(".filter-btn").forEach((item) => {
      item.classList.remove("active");
      item.setAttribute("aria-selected", "false");
    });
    button.classList.add("active");
    button.setAttribute("aria-selected", "true");
    activeFilter = button.dataset.filter;
    flipped = false;
    renderFan();
  }));

  $("#previous").addEventListener("click", () => step(-1));
  $("#next").addEventListener("click", () => step(1));
  $("#flip").addEventListener("click", () => { flipped = !flipped; computeTransforms(); renderCaption(); });
  $("#preview").addEventListener("click", () => addActive(true));
  $("#acquire").addEventListener("click", () => addActive(false));
  $("#open-vault").addEventListener("click", openVault);
  $("#close-vault").addEventListener("click", closeVault);
  $("#backdrop").addEventListener("click", closeVault);
  $("#export").addEventListener("click", exportVault);
  $("#auth-open").addEventListener("click", openAuth);
  $("#auth-close").addEventListener("click", () => dialog.close());
  $("#signout").addEventListener("click", () => { signOut(); notify("Signed out."); });
  dialog.addEventListener("click", (event) => { if (event.target === dialog) dialog.close(); });
  $("#auth-switch").addEventListener("click", () => {
    authMode = authMode === "login" ? "register" : "login";
    $("#auth-error").textContent = "";
    updateAuthMode();
  });
  $("#auth-form").addEventListener("submit", async (event) => {
    event.preventDefault();
    const submit = $("#auth-submit");
    submit.disabled = true;
    $("#auth-error").textContent = "";
    try {
      const body = JSON.stringify({ username: $("#username").value, password: $("#password").value });
      const response = await api(authMode === "register" ? "/register" : "/login", { method: "POST", body });
      token = (await response.json()).token;
      localStorage.setItem(tokenKey, token);
      dialog.close();
      await syncAccount();
      notify(`Welcome, ${activeUsername}.`);
      $("#auth-form").reset();
    } catch (error) {
      $("#auth-error").textContent = error.message;
    } finally {
      submit.disabled = false;
    }
  });

  window.addEventListener("scroll", () => $("#header").classList.toggle("scrolled", window.scrollY > 32));
  window.addEventListener("resize", computeTransforms);
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape") closeVault();
    else if (event.key === "ArrowLeft" && !dialog.open) step(-1);
    else if (event.key === "ArrowRight" && !dialog.open) step(1);
  });

  renderFan();
  renderVault();
  loadListings();
  syncAccount();
})();
