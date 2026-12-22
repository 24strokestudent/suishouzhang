/**
 * 第六稿外观的补充脚本（只做展示，不发请求、不改动现有脚本和接口）。
 * 1. 顶栏头像显示用户名首字（用户名由 common.js 写入 #current-user）。
 * 2. 空状态：给脚本生成的 td.empty / li.empty 标记说明文字，由 app.css 画出第六稿的空状态插图。
 * 3. 分类页标题右侧显示「N 个分类」。
 */
(function () {
  "use strict";

  var userEl = document.getElementById("current-user");
  var avatar = document.getElementById("user-avatar");

  function syncAvatar() {
    if (!userEl || !avatar) return;
    var name = (userEl.textContent || "").trim();
    var first = name ? Array.from(name)[0] : "";
    if (avatar.textContent !== first) avatar.textContent = first;
  }

  function decorateEmpty(el) {
    var text = (el.textContent || "").trim();
    var sub = "";
    if (/后端尚未连接/.test(text)) sub = "后端连接后，这里会显示真实记录。";
    else if (/还没有记录|没有符合条件/.test(text)) sub = "记一笔之后，这里会显示记录。";
    else if (/还没有分类/.test(text)) sub = "在上方添加一个分类。";
    if (/分类/.test(text) && /后端尚未连接/.test(text)) sub = "";
    var illustrated = Boolean(sub) || /后端尚未连接|还没有|没有符合条件|加载失败/.test(text);
    if (!illustrated) {
      el.removeAttribute("data-empty-msg");
      el.removeAttribute("data-empty-sub");
      return;
    }
    if (el.getAttribute("data-empty-msg") !== text) el.setAttribute("data-empty-msg", text);
    if (el.getAttribute("data-empty-sub") !== sub) el.setAttribute("data-empty-sub", sub);
  }

  function syncCounts(type) {
    var list = document.getElementById(type + "-list");
    if (!list) return;
    var panel = list.closest(".panel");
    var cnt = panel && panel.querySelector(".cat-head .cnt");
    if (!cnt) return;
    var n = list.querySelectorAll("li[data-id]").length;
    var hasEmpty = Boolean(list.querySelector("li.empty"));
    var text = hasEmpty && n === 0 ? "" : n + " 个分类";
    if (cnt.textContent !== text) cnt.textContent = text;
  }

  function refresh() {
    syncAvatar();
    Array.prototype.forEach.call(document.querySelectorAll("td.empty, li.empty"), decorateEmpty);
    syncCounts("income");
    syncCounts("expense");
  }

  refresh();
  new MutationObserver(refresh).observe(document.body, {
    childList: true,
    subtree: true,
    characterData: true,
  });
})();
