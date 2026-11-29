// Страница статистики: данные подгружаются через fetch() с JSON-эндпоинтов
// и передаются в Chart.js. Страница при этом не перезагружается.
(function () {
  "use strict";

  var palette = ["#2563eb", "#16a34a", "#f59e0b", "#dc2626", "#9333ea", "#0891b2", "#db2777", "#65a30d"];
  var monthNames = ["Янв", "Фев", "Мар", "Апр", "Май", "Июн", "Июл", "Авг", "Сен", "Окт", "Ноя", "Дек"];

  // Цвета текста и сетки берём из CSS-переменных, чтобы графики подходили к тёмной теме.
  var css = getComputedStyle(document.documentElement);
  if (window.Chart) {
    Chart.defaults.color = css.getPropertyValue("--muted").trim() || "#6b7280";
    Chart.defaults.borderColor = css.getPropertyValue("--border").trim() || "#e2e5ea";
  }

  var fmt = new Intl.NumberFormat("ru-RU", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

  var catChart = null;
  var monthChart = null;

  function el(id) { return document.getElementById(id); }

  // Запрос JSON. Ошибки сервера превращаем в исключение с понятным текстом.
  function getJSON(url) {
    return fetch(url, { headers: { Accept: "application/json" } }).then(function (resp) {
      if (resp.status === 401) {
        window.location.href = "/login";
        throw new Error("Требуется вход");
      }
      return resp.json().catch(function () { return {}; }).then(function (body) {
        if (!resp.ok) { throw new Error(body.error || "Ошибка сервера: " + resp.status); }
        return body;
      });
    });
  }

  function destroy(chart) { if (chart) { chart.destroy(); } return null; }

  function loadCategories() {
    var params = new URLSearchParams();
    if (el("from").value) { params.set("from", el("from").value); }
    if (el("to").value) { params.set("to", el("to").value); }
    var msg = el("cat-msg");

    getJSON("/api/stats/by-category?" + params.toString()).then(function (data) {
      catChart = destroy(catChart);
      if (data.items.length === 0) {
        msg.textContent = "За выбранный период трат нет.";
        return;
      }
      msg.textContent = "Всего за период: " + fmt.format(data.total);
      catChart = new Chart(el("cat-chart"), {
        type: "pie",
        data: {
          labels: data.items.map(function (i) { return i.category; }),
          datasets: [{
            data: data.items.map(function (i) { return i.total; }),
            backgroundColor: data.items.map(function (_, n) { return palette[n % palette.length]; }),
            borderWidth: 1
          }]
        },
        options: {
          responsive: true,
          maintainAspectRatio: false,
          plugins: {
            tooltip: { callbacks: { label: function (c) { return c.label + ": " + fmt.format(c.parsed); } } }
          }
        }
      });
    }).catch(function (err) {
      catChart = destroy(catChart);
      msg.textContent = err.message;
    });
  }

  function loadMonths() {
    var msg = el("month-msg");
    var year = el("year").value;

    getJSON("/api/stats/by-month?year=" + encodeURIComponent(year)).then(function (data) {
      monthChart = destroy(monthChart);
      msg.textContent = data.total === 0
        ? "В " + data.year + " году трат нет."
        : "Всего за " + data.year + " год: " + fmt.format(data.total);
      monthChart = new Chart(el("month-chart"), {
        type: "bar",
        data: {
          labels: monthNames,
          datasets: [{
            label: "Расходы, " + data.year,
            data: data.months.map(function (m) { return m.total; }),
            backgroundColor: palette[0]
          }]
        },
        options: {
          responsive: true,
          maintainAspectRatio: false,
          scales: { y: { beginAtZero: true } },
          plugins: {
            tooltip: { callbacks: { label: function (c) { return fmt.format(c.parsed.y); } } }
          }
        }
      });
    }).catch(function (err) {
      monthChart = destroy(monthChart);
      msg.textContent = err.message;
    });
  }

  el("from").addEventListener("change", loadCategories);
  el("to").addEventListener("change", loadCategories);
  el("year").addEventListener("change", loadMonths);
  el("reset").addEventListener("click", function () {
    el("from").value = "";
    el("to").value = "";
    loadCategories();
  });

  if (!window.Chart) {
    el("cat-msg").textContent = "Не удалось загрузить Chart.js (нужен доступ к интернету).";
    el("month-msg").textContent = el("cat-msg").textContent;
    return;
  }
  loadCategories();
  loadMonths();
})();
