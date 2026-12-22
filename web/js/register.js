(function () {
  "use strict";

  var form = LedgerUI.$("#register-form");
  var flash = LedgerUI.$("#flash");
  var submitBtn = LedgerUI.$("#submit-btn");

  LedgerUI.bootAuth(function () {
    form.addEventListener("submit", async function (event) {
      event.preventDefault();
      LedgerUI.showFlash(flash, "");
      var username = LedgerUI.$("#username").value.trim();
      var password = LedgerUI.$("#password").value;
      var password2 = LedgerUI.$("#password2").value;

      if (username.length < 3) {
        LedgerUI.showFlash(flash, "用户名至少 3 个字符", "error");
        return;
      }
      if (password.length < 6) {
        LedgerUI.showFlash(flash, "密码至少 6 个字符", "error");
        return;
      }
      if (password !== password2) {
        LedgerUI.showFlash(flash, "两次输入的密码不一致", "error");
        return;
      }

      LedgerUI.setBusy(submitBtn, true, "注册中…");
      try {
        await LedgerAPI.register(username, password);
        location.href = "login.html?registered=1";
      } catch (err) {
        LedgerUI.handleActionError(err, flash);
      } finally {
        LedgerUI.setBusy(submitBtn, false);
      }
    });
  });
})();
