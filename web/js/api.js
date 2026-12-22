/**
 * 记账前端唯一的接口入口。
 * 所有请求都走同源相对路径 /api，登录后自动带上 Authorization: Bearer <token>。
 * 页面脚本只调用 LedgerAPI 上的方法，不要在页面里直接 fetch。
 *
 * 约定详见仓库根目录 API.md。
 */
(function (global) {
  "use strict";

  var TOKEN_KEY = "ledger_token";
  var API_BASE = "/api";
  var BACKEND_MESSAGE = "后端尚未连接。页面可以浏览，登录、记账和分类管理需要 Gin 接口可用后才能使用。";

  function ApiError(message, options) {
    var err = new Error(message);
    err.name = "ApiError";
    err.status = options && options.status ? options.status : 0;
    err.code = options && options.code ? options.code : "API_ERROR";
    err.body = options && options.body ? options.body : null;
    return err;
  }

  function getToken() {
    try {
      return localStorage.getItem(TOKEN_KEY) || "";
    } catch (err) {
      return "";
    }
  }

  function setToken(token) {
    localStorage.setItem(TOKEN_KEY, token);
  }

  function clearToken() {
    try {
      localStorage.removeItem(TOKEN_KEY);
    } catch (err) {
      /* ignore quota / privacy mode */
    }
  }

  function buildUrl(path, query) {
    var url = API_BASE + path;
    if (!query) return url;
    var params = new URLSearchParams();
    Object.keys(query).forEach(function (key) {
      var value = query[key];
      if (value === undefined || value === null || value === "") return;
      params.set(key, String(value));
    });
    var qs = params.toString();
    return qs ? url + "?" + qs : url;
  }

  function looksLikeJson(text) {
    var trimmed = (text || "").trim();
    if (!trimmed) return false;
    var first = trimmed.charAt(0);
    return first === "{" || first === "[";
  }

  function backendUnavailable(status) {
    return ApiError(BACKEND_MESSAGE, {
      status: status || 0,
      code: "BACKEND_UNAVAILABLE",
    });
  }

  async function request(method, path, options) {
    options = options || {};
    var headers = { Accept: "application/json" };
    if (options.body !== undefined) {
      headers["Content-Type"] = "application/json";
    }
    if (options.auth !== false) {
      var token = getToken();
      if (token) headers.Authorization = "Bearer " + token;
    }

    var response;
    try {
      response = await fetch(buildUrl(path, options.query), {
        method: method,
        headers: headers,
        body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
      });
    } catch (networkError) {
      throw backendUnavailable(0);
    }

    if (response.status === 204) {
      return null;
    }

    var text = "";
    try {
      text = await response.text();
    } catch (readError) {
      throw backendUnavailable(response.status);
    }

    var data = null;
    if (text && looksLikeJson(text)) {
      try {
        data = JSON.parse(text);
      } catch (parseError) {
        data = null;
      }
    }

    var contentType = response.headers.get("content-type") || "";
    var jsonResponse = contentType.indexOf("application/json") !== -1 || data !== null;

    // 静态服务器或尚未实现的路由通常返回 HTML 404/405，按“后端未连接”处理。
    if (
      !jsonResponse &&
      (response.status === 404 ||
        response.status === 405 ||
        response.status === 501 ||
        response.status === 502 ||
        response.status === 503 ||
        response.status === 504)
    ) {
      throw backendUnavailable(response.status);
    }

    if (!response.ok) {
      var message =
        (data && data.error) ||
        (response.status === 401 ? "未登录或登录已过期" : "请求失败（" + response.status + "）");
      throw ApiError(message, {
        status: response.status,
        code: response.status === 401 ? "UNAUTHORIZED" : "API_ERROR",
        body: data,
      });
    }

    return data;
  }

  function listItems(data) {
    if (!data) return [];
    if (Array.isArray(data)) return data;
    if (Array.isArray(data.items)) return data.items;
    return [];
  }

  global.LedgerAPI = {
    TOKEN_KEY: TOKEN_KEY,
    BACKEND_MESSAGE: BACKEND_MESSAGE,
    getToken: getToken,
    setToken: setToken,
    clearToken: clearToken,
    isLoggedIn: function () {
      return Boolean(getToken());
    },
    listItems: listItems,

    register: function (username, password) {
      return request("POST", "/auth/register", {
        auth: false,
        body: { username: username, password: password },
      });
    },

    login: function (username, password) {
      return request("POST", "/auth/login", {
        auth: false,
        body: { username: username, password: password },
      });
    },

    logout: function () {
      return request("POST", "/auth/logout", { body: {} });
    },

    me: function () {
      return request("GET", "/auth/me");
    },

    listCategories: function (type) {
      return request("GET", "/categories", { query: { type: type || "" } });
    },

    createCategory: function (name, type) {
      return request("POST", "/categories", {
        body: { name: name, type: type },
      });
    },

    updateCategory: function (id, name) {
      return request("PUT", "/categories/" + encodeURIComponent(id), {
        body: { name: name },
      });
    },

    deleteCategory: function (id) {
      return request("DELETE", "/categories/" + encodeURIComponent(id));
    },

    listRecords: function (filters) {
      filters = filters || {};
      return request("GET", "/records", {
        query: {
          month: filters.month,
          type: filters.type,
          category_id: filters.category_id,
          page: filters.page,
          page_size: filters.page_size,
        },
      });
    },

    getRecord: function (id) {
      return request("GET", "/records/" + encodeURIComponent(id));
    },

    createRecord: function (payload) {
      return request("POST", "/records", { body: payload });
    },

    updateRecord: function (id, payload) {
      return request("PUT", "/records/" + encodeURIComponent(id), { body: payload });
    },

    deleteRecord: function (id) {
      return request("DELETE", "/records/" + encodeURIComponent(id));
    },

    summary: function (month) {
      return request("GET", "/summary", { query: { month: month } });
    },
  };
})(window);
