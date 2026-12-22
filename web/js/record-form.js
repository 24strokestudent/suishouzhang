(function () {
  "use strict";

  var recordId = LedgerUI.queryParam("id");
  var form = LedgerUI.$("#record-form");
  var flash = LedgerUI.$("#flash");
  var submitBtn = LedgerUI.$("#submit-btn");
  var typeSelect = LedgerUI.$("#type");
  var categorySelect = LedgerUI.$("#category_id");
  var backendAvailable = false;
  var categories = [];

  function escapeHtml(value) {
    return String(value)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function fillCategories(preferredId) {
    var type = typeSelect.value;
    var options = ['<option value="">请选择分类</option>'];
    categories.forEach(function (item) {
      if (item.type !== type) return;
      options.push(
        '<option value="' +
          escapeHtml(item.id) +
          '">' +
          escapeHtml(item.name) +
          "</option>"
      );
    });
    categorySelect.innerHTML = options.join("");
    if (preferredId) categorySelect.value = String(preferredId);
  }

  async function loadCategories(preferredId) {
    if (!backendAvailable) {
      categories = [];
      fillCategories();
      return;
    }
    var data = await LedgerAPI.listCategories(typeSelect.value);
    categories = LedgerAPI.listItems(data);
    fillCategories(preferredId);
  }

  async function loadRecord() {
    if (!recordId) return;
    LedgerUI.$("#form-title").textContent = "编辑记录";
    document.title = "编辑记录 · 随手账";
    if (!backendAvailable) {
      LedgerUI.showFlash(flash, "后端尚未连接，暂时无法读取这条记录。", "warn");
      return;
    }
    var record = await LedgerAPI.getRecord(recordId);
    LedgerUI.$("#amount").value = record.amount;
    typeSelect.value = record.type === "income" ? "income" : "expense";
    LedgerUI.$("#occurred_on").value = record.occurred_on || LedgerUI.today();
    LedgerUI.$("#note").value = record.note || "";
    await loadCategories(record.category_id);
  }

  LedgerUI.bootProtected(async function (state) {
    backendAvailable = state.backendAvailable;
    LedgerUI.$("#occurred_on").value = LedgerUI.today();

    typeSelect.addEventListener("change", function () {
      loadCategories().catch(function (err) {
        LedgerUI.handleActionError(err, flash);
      });
    });

    form.addEventListener("submit", async function (event) {
      event.preventDefault();
      LedgerUI.showFlash(flash, "");

      var payload = {
        amount: Number(LedgerUI.$("#amount").value),
        type: typeSelect.value,
        category_id: Number(categorySelect.value),
        occurred_on: LedgerUI.$("#occurred_on").value,
        note: LedgerUI.$("#note").value.trim(),
      };

      if (!payload.amount || payload.amount <= 0) {
        LedgerUI.showFlash(flash, "金额必须大于 0", "error");
        return;
      }
      if (!payload.category_id) {
        LedgerUI.showFlash(flash, "请选择分类", "error");
        return;
      }

      LedgerUI.setBusy(submitBtn, true, "保存中…");
      try {
        if (recordId) {
          await LedgerAPI.updateRecord(recordId, payload);
        } else {
          await LedgerAPI.createRecord(payload);
        }
        location.href = "records.html";
      } catch (err) {
        LedgerUI.handleActionError(err, flash);
      } finally {
        LedgerUI.setBusy(submitBtn, false);
      }
    });

    try {
      await loadCategories();
      await loadRecord();
    } catch (err) {
      LedgerUI.handleActionError(err, flash);
    }
  });
})();
