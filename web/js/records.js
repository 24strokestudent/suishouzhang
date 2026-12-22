(function () {
  "use strict";

  var PAGE_SIZE = 10;
  var state = {
    backendAvailable: false,
    page: 1,
    total: 0,
    categories: [],
  };

  var flash = LedgerUI.$("#flash");
  var body = LedgerUI.$("#records-body");
  var monthInput = LedgerUI.$("#month");
  var typeSelect = LedgerUI.$("#type");
  var categorySelect = LedgerUI.$("#category_id");
  var pagerInfo = LedgerUI.$("#pager-info");
  var prevBtn = LedgerUI.$("#prev-btn");
  var nextBtn = LedgerUI.$("#next-btn");

  function escapeHtml(value) {
    return String(value)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function renderEmpty(message) {
    body.innerHTML = '<tr><td colspan="6" class="empty">' + message + "</td></tr>";
  }

  function fillCategories() {
    var type = typeSelect.value;
    var selected = categorySelect.value;
    var options = ['<option value="">全部</option>'];
    state.categories.forEach(function (item) {
      if (type && item.type !== type) return;
      options.push(
        '<option value="' +
          escapeHtml(item.id) +
          '">' +
          escapeHtml(item.name) +
          "（" +
          LedgerUI.typeLabel(item.type) +
          "）</option>"
      );
    });
    categorySelect.innerHTML = options.join("");
    if (selected) categorySelect.value = selected;
  }

  function renderRows(items) {
    if (!items.length) {
      renderEmpty("没有符合条件的记录。");
      return;
    }
    body.innerHTML = items
      .map(function (item) {
        var type = item.type === "income" ? "income" : "expense";
        return (
          "<tr>" +
          "<td>" + escapeHtml(item.occurred_on || "—") + "</td>" +
          '<td><span class="tag ' + type + '">' + LedgerUI.typeLabel(item.type) + "</span></td>" +
          "<td>" + escapeHtml(item.category_name || "—") + "</td>" +
          '<td class="amount ' + type + '">' + LedgerUI.formatMoney(item.amount) + "</td>" +
          "<td>" + escapeHtml(item.note || "—") + "</td>" +
          '<td><div class="row-actions">' +
          '<a class="btn btn-secondary btn-small" href="record.html?id=' +
          encodeURIComponent(item.id) +
          '">编辑</a>' +
          '<button type="button" class="btn btn-danger btn-small" data-delete="' +
          escapeHtml(item.id) +
          '">删除</button>' +
          "</div></td>" +
          "</tr>"
        );
      })
      .join("");
  }

  function updatePager() {
    var pages = Math.max(1, Math.ceil(state.total / PAGE_SIZE));
    pagerInfo.textContent = "第 " + state.page + " / " + pages + " 页，共 " + state.total + " 条";
    prevBtn.disabled = state.page <= 1;
    nextBtn.disabled = state.page >= pages;
  }

  async function loadCategories() {
    if (!state.backendAvailable) {
      state.categories = [];
      fillCategories();
      return;
    }
    var data = await LedgerAPI.listCategories("");
    state.categories = LedgerAPI.listItems(data);
    fillCategories();
  }

  async function loadRecords() {
    LedgerUI.showFlash(flash, "");
    if (!state.backendAvailable) {
      state.total = 0;
      renderEmpty("后端尚未连接，暂时无法加载流水。");
      updatePager();
      return;
    }

    try {
      var data = await LedgerAPI.listRecords({
        month: monthInput.value,
        type: typeSelect.value,
        category_id: categorySelect.value,
        page: state.page,
        page_size: PAGE_SIZE,
      });
      var items = LedgerAPI.listItems(data);
      state.total = data && typeof data.total === "number" ? data.total : items.length;
      if (data && data.page) state.page = data.page;
      renderRows(items);
      updatePager();
    } catch (err) {
      state.total = 0;
      renderEmpty("加载失败。");
      updatePager();
      LedgerUI.handleActionError(err, flash);
    }
  }

  LedgerUI.bootProtected(async function (boot) {
    state.backendAvailable = boot.backendAvailable;
    monthInput.value = LedgerUI.currentMonth();
    updatePager();

    LedgerUI.$("#filter-form").addEventListener("submit", function (event) {
      event.preventDefault();
      state.page = 1;
      loadRecords();
    });

    typeSelect.addEventListener("change", function () {
      categorySelect.value = "";
      fillCategories();
    });

    prevBtn.addEventListener("click", function () {
      if (state.page > 1) {
        state.page -= 1;
        loadRecords();
      }
    });

    nextBtn.addEventListener("click", function () {
      state.page += 1;
      loadRecords();
    });

    body.addEventListener("click", async function (event) {
      var button = event.target.closest("[data-delete]");
      if (!button) return;
      if (!confirm("确定删除这条记录吗？")) return;
      try {
        await LedgerAPI.deleteRecord(button.getAttribute("data-delete"));
        await loadRecords();
      } catch (err) {
        LedgerUI.handleActionError(err, flash);
      }
    });

    try {
      await loadCategories();
    } catch (err) {
      LedgerUI.handleActionError(err, flash);
    }
    await loadRecords();
  });
})();
