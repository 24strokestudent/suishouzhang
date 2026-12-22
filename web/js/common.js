/**
 * 页面共用：导航高亮、金额格式、后端未连接提示、登录态检查。
 */
(function (global) {
  "use strict";

  function $(selector, root) {
    return (root || document).querySelector(selector);
  }

  function $all(selector, root) {
    return Array.prototype.slice.call((root || document).querySelectorAll(selector));
  }

  function pad(n) {
    return String(n).padStart(2, "0");
  }

  function currentMonth() {
    var now = new Date();
    return now.getFullYear() + "-" + pad(now.getMonth() + 1);
  }

  function today() {
    var now = new Date();
    return now.getFullYear() + "-" + pad(now.getMonth() + 1) + "-" + pad(now.getDate());
  }

  function formatMoney(value) {
    var number = Number(value);
    if (!isFinite(number)) return "—";
    return number.toLocaleString("zh-CN", {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    });
  }

  function typeLabel(type) {
    if (type === "income") return "收入";
    if (type === "expense") return "支出";
    return type || "—";
  }

  function isBackendUnavailable(err) {
    return Boolean(err && err.code === "BACKEND_UNAVAILABLE");
  }

  function showBanner(message) {
    var banner = $("#backend-banner");
    if (!banner) return;
    if (!message) {
      banner.textContent = "";
      banner.classList.add("hidden");
      return;
    }
    banner.textContent = message;
    banner.classList.remove("hidden");
  }

  function showFlash(element, message, kind) {
    if (!element) return;
    element.textContent = message || "";
    element.className = "flash";
    if (kind) element.classList.add("flash-" + kind);
    if (!message) element.classList.add("hidden");
  }

  function setBusy(button, busy, busyText) {
    if (!button) return;
    if (busy) {
      button.dataset.label = button.textContent;
      button.disabled = true;
      button.textContent = busyText || "请稍候…";
    } else {
      button.disabled = false;
      if (button.dataset.label) button.textContent = button.dataset.label;
    }
  }

  function queryParam(name) {
    return new URLSearchParams(location.search).get(name);
  }

  function bindChrome() {
    var page = document.body.getAttribute("data-page");
    $all("[data-nav]").forEach(function (link) {
      if (link.getAttribute("data-nav") === page) link.classList.add("active");
    });

    var logoutBtn = $("#logout-btn");
    if (!logoutBtn) return;
    logoutBtn.addEventListener("click", async function () {
      try {
        await LedgerAPI.logout();
      } catch (err) {
        /* 后端未连接时也清掉本地登录态 */
      }
      LedgerAPI.clearToken();
      location.href = "login.html";
    });
  }

  async function probeBackend() {
    try {
      await LedgerAPI.me();
      return { available: true, user: null, unauthorized: false };
    } catch (err) {
      if (isBackendUnavailable(err)) {
        return { available: false, user: null, unauthorized: false };
      }
      if (err && err.code === "UNAUTHORIZED") {
        return { available: true, user: null, unauthorized: true };
      }
      return { available: true, user: null, unauthorized: false, error: err };
    }
  }

  async function bootAuth(onReady) {
    if (LedgerAPI.isLoggedIn()) {
      try {
        await LedgerAPI.me();
        location.replace("index.html");
        return;
      } catch (err) {
        if (isBackendUnavailable(err)) {
          showBanner(LedgerAPI.BACKEND_MESSAGE);
        } else if (err && err.code === "UNAUTHORIZED") {
          LedgerAPI.clearToken();
        }
      }
    } else {
      var probe = await probeBackend();
      if (!probe.available) showBanner(LedgerAPI.BACKEND_MESSAGE);
    }
    await onReady();
  }

  async function bootProtected(onReady) {
    bindChrome();
    try {
      var me = await LedgerAPI.me();
      var userEl = $("#current-user");
      if (userEl) userEl.textContent = me && me.username ? me.username : "";
      await onReady({ backendAvailable: true, user: me });
    } catch (err) {
      if (isBackendUnavailable(err)) {
        showBanner(LedgerAPI.BACKEND_MESSAGE);
        await onReady({ backendAvailable: false, user: null });
        return;
      }
      if (err && err.code === "UNAUTHORIZED") {
        LedgerAPI.clearToken();
        location.replace("login.html");
        return;
      }
      showBanner((err && err.message) || "加载失败");
      await onReady({ backendAvailable: false, user: null });
    }
  }

  function handleActionError(err, flashEl) {
    if (isBackendUnavailable(err)) {
      showBanner(LedgerAPI.BACKEND_MESSAGE);
      showFlash(flashEl, LedgerAPI.BACKEND_MESSAGE, "warn");
      return;
    }
    if (err && err.code === "UNAUTHORIZED") {
      LedgerAPI.clearToken();
      location.replace("login.html");
      return;
    }
    showFlash(flashEl, (err && err.message) || "操作失败", "error");
  }

  global.LedgerUI = {
    $: $,
    $all: $all,
    currentMonth: currentMonth,
    today: today,
    formatMoney: formatMoney,
    typeLabel: typeLabel,
    isBackendUnavailable: isBackendUnavailable,
    showBanner: showBanner,
    showFlash: showFlash,
    setBusy: setBusy,
    queryParam: queryParam,
    bootAuth: bootAuth,
    bootProtected: bootProtected,
    handleActionError: handleActionError,
  };
})(window);
