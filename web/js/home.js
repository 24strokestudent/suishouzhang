(function () {
  "use strict";

  var monthInput = LedgerUI.$("#month");
  var flash = LedgerUI.$("#flash");
  var recentBody = LedgerUI.$("#recent-body");

  function renderEmpty(message) {
    recentBody.innerHTML = '<tr><td colspan="5" class="empty">' + message + "</td></tr>";
  }

  function renderSummary(summary) {
    LedgerUI.$("#sum-income").textContent = summary ? LedgerUI.formatMoney(summary.income) : "—";
    LedgerUI.$("#sum-expense").textContent = summary ? LedgerUI.formatMoney(summary.expense) : "—";
    LedgerUI.$("#sum-balance").textContent = summary ? LedgerUI.formatMoney(summary.balance) : "—";
  }

  function renderRecent(items) {
    if (!items.length) {
      renderEmpty("这个月还没有记录。");
      return;
    }
    recentBody.innerHTML = items
      .map(function (item) {
        var type = item.type === "income" ? "income" : "expense";
        return (
          "<tr>" +
          "<td>" + escapeHtml(item.occurred_on || "—") + "</td>" +
          '<td><span class="tag ' + type + '">' + LedgerUI.typeLabel(item.type) + "</span></td>" +
          "<td>" + escapeHtml(item.category_name || "—") + "</td>" +
          '<td class="amount ' + type + '">' + LedgerUI.formatMoney(item.amount) + "</td>" +
          "<td>" + escapeHtml(item.note || "—") + "</td>" +
          "</tr>"
        );
      })
      .join("");
  }

  function escapeHtml(value) {
    return String(value)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  async function loadHome(backendAvailable) {
    LedgerUI.showFlash(flash, "");
    if (!backendAvailable) {
      renderSummary(null);
      renderEmpty("后端尚未连接，暂时无法加载汇总和记录。");
      return;
    }

    var month = monthInput.value || LedgerUI.currentMonth();
    try {
      var summary = await LedgerAPI.summary(month);
      var records = await LedgerAPI.listRecords({
        month: month,
        page: 1,
        page_size: 8,
      });
      renderSummary(summary || { income: 0, expense: 0, balance: 0 });
      renderRecent(LedgerAPI.listItems(records));
    } catch (err) {
      renderSummary(null);
      renderEmpty("加载失败。");
      LedgerUI.handleActionError(err, flash);
    }
  }

  LedgerUI.bootProtected(function (state) {
    monthInput.value = LedgerUI.currentMonth();
    monthInput.addEventListener("change", function () {
      loadHome(state.backendAvailable);
    });
    return loadHome(state.backendAvailable);
  });
})();
