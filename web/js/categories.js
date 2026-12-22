(function () {
  "use strict";

  var flash = LedgerUI.$("#flash");
  var backendAvailable = false;

  function escapeHtml(value) {
    return String(value)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function listEl(type) {
    return LedgerUI.$("#" + type + "-list");
  }

  function renderList(type, items, message) {
    var list = listEl(type);
    if (message) {
      list.innerHTML = '<li class="empty">' + message + "</li>";
      return;
    }
    if (!items.length) {
      list.innerHTML = '<li class="empty">还没有分类，先添加一个。</li>';
      return;
    }
    list.innerHTML = items
      .map(function (item) {
        return (
          '<li data-id="' +
          escapeHtml(item.id) +
          '">' +
          '<span class="name">' +
          escapeHtml(item.name) +
          "</span>" +
          '<div class="row-actions">' +
          '<button type="button" class="btn btn-secondary btn-small" data-rename="' +
          escapeHtml(item.id) +
          '">重命名</button>' +
          '<button type="button" class="btn btn-danger btn-small" data-delete="' +
          escapeHtml(item.id) +
          '">删除</button>' +
          "</div></li>"
        );
      })
      .join("");
  }

  async function loadAll() {
    LedgerUI.showFlash(flash, "");
    if (!backendAvailable) {
      renderList("income", [], "后端尚未连接，暂时无法加载分类。");
      renderList("expense", [], "后端尚未连接，暂时无法加载分类。");
      return;
    }
    try {
      var income = await LedgerAPI.listCategories("income");
      var expense = await LedgerAPI.listCategories("expense");
      renderList("income", LedgerAPI.listItems(income));
      renderList("expense", LedgerAPI.listItems(expense));
    } catch (err) {
      renderList("income", [], "加载失败。");
      renderList("expense", [], "加载失败。");
      LedgerUI.handleActionError(err, flash);
    }
  }

  function startRename(li, id, currentName) {
    li.innerHTML =
      '<div class="inline-edit">' +
      '<input type="text" maxlength="20" value="' +
      escapeHtml(currentName) +
      '" />' +
      '<button type="button" class="btn btn-small" data-save="' +
      escapeHtml(id) +
      '">保存</button>' +
      '<button type="button" class="btn btn-secondary btn-small" data-cancel="1">取消</button>' +
      "</div>";
    var input = li.querySelector("input");
    if (input) input.focus();
  }

  LedgerUI.bootProtected(async function (state) {
    backendAvailable = state.backendAvailable;

    LedgerUI.$all("[data-add-form]").forEach(function (form) {
      form.addEventListener("submit", async function (event) {
        event.preventDefault();
        var type = form.getAttribute("data-add-form");
        var input = form.querySelector("input");
        var name = input.value.trim();
        if (!name) {
          LedgerUI.showFlash(flash, "请填写分类名称", "error");
          return;
        }
        try {
          await LedgerAPI.createCategory(name, type);
          input.value = "";
          await loadAll();
        } catch (err) {
          LedgerUI.handleActionError(err, flash);
        }
      });
    });

    document.addEventListener("click", async function (event) {
      var renameBtn = event.target.closest("[data-rename]");
      var deleteBtn = event.target.closest("[data-delete]");
      var saveBtn = event.target.closest("[data-save]");
      var cancelBtn = event.target.closest("[data-cancel]");

      if (cancelBtn) {
        await loadAll();
        return;
      }

      if (renameBtn) {
        var renameLi = renameBtn.closest("li");
        var current = renameLi.querySelector(".name");
        startRename(renameLi, renameBtn.getAttribute("data-rename"), current ? current.textContent : "");
        return;
      }

      if (saveBtn) {
        var saveLi = saveBtn.closest("li");
        var nameInput = saveLi.querySelector("input");
        var nextName = nameInput ? nameInput.value.trim() : "";
        if (!nextName) {
          LedgerUI.showFlash(flash, "分类名称不能为空", "error");
          return;
        }
        try {
          await LedgerAPI.updateCategory(saveBtn.getAttribute("data-save"), nextName);
          await loadAll();
        } catch (err) {
          LedgerUI.handleActionError(err, flash);
        }
        return;
      }

      if (deleteBtn) {
        if (!confirm("确定删除这个分类吗？")) return;
        try {
          await LedgerAPI.deleteCategory(deleteBtn.getAttribute("data-delete"));
          await loadAll();
        } catch (err) {
          LedgerUI.handleActionError(err, flash);
        }
      }
    });

    await loadAll();
  });
})();
