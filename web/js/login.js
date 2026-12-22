(function () {
  "use strict";

  var form = LedgerUI.$("#login-form");
  var flash = LedgerUI.$("#flash");
  var submitBtn = LedgerUI.$("#submit-btn");

  LedgerUI.bootAuth(function () {
    if (LedgerUI.queryParam("registered") === "1") {
      LedgerUI.showFlash(flash, "注册成功，请登录。", "ok");
    }

    form.addEventListener("submit", async function (event) {
      event.preventDefault();
      LedgerUI.showFlash(flash, "");
      var username = LedgerUI.$("#username").value.trim();
      var password = LedgerUI.$("#password").value;
      if (!username || !password) {
        LedgerUI.showFlash(flash, "请填写用户名和密码", "error");
        return;
      }

      LedgerUI.setBusy(submitBtn, true, "登录中…");
      try {
        var result = await LedgerAPI.login(username, password);
        if (!result || !result.token) {
          LedgerUI.showFlash(flash, "登录成功，但响应里没有 token", "error");
          return;
        }
        LedgerAPI.setToken(result.token);
        location.href = "index.html";
      } catch (err) {
        LedgerUI.handleActionError(err, flash);
      } finally {
        LedgerUI.setBusy(submitBtn, false);
      }
    });
  });
})();
