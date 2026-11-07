// The browser version of the game. It uses only the public API under /api,
// which never sends the answer key. The score lives in memory: nothing is
// stored in the browser.
"use strict";

(function () {
  // A solved claim gives 2 points (see detective/judge.go).
  const POINTS_PER_CLAIM = 2;

  const $ = (id) => document.getElementById(id);

  const state = {
    game: null, // the case from GET /api/case
    index: 0, // the current claim
    score: 0,
    step: "choose", // choose | evidence | solved
    verdict: "", // "correct" or "mistake" while the child picks a clue
    hints: [], // hints shown for the current claim
    busy: false, // a request is running
  };

  async function api(method, path, body) {
    const opts = { method: method, headers: {} };
    if (body !== undefined) {
      opts.headers["Content-Type"] = "application/json";
      opts.body = JSON.stringify(body);
    }
    const resp = await fetch("/api" + path, opts);
    const data = await resp.json();
    if (!resp.ok) {
      throw new Error(data.error || "request failed");
    }
    return data;
  }

  function claim() {
    return state.game.claims[state.index];
  }

  function show(name) {
    for (const s of ["loading", "start", "claim", "end"]) {
      $("screen-" + s).hidden = s !== name;
    }
    stopReading();
  }

  function setFeedback(text, why) {
    $("feedback-text").textContent = text || "";
    $("feedback-why").textContent = why ? "Why: " + why : "";
  }

  // Screens

  function showStart() {
    state.index = 0;
    state.score = 0;
    $("case-title").textContent = state.game.title;
    $("case-intro").textContent = state.game.intro;
    show("start");
    $("case-title").focus();
  }

  function showClaim() {
    state.step = "choose";
    state.verdict = "";
    state.hints = [];
    setFeedback("", "");
    show("claim");
    renderClaim();
    $("progress").focus();
  }

  function showEnd() {
    const max = state.game.claims.length * POINTS_PER_CLAIM;
    $("score").textContent = "Score: " + state.score + " of " + max + ".";
    show("end");
    $("end-title").focus();
  }

  function renderClaim() {
    const c = claim();
    const last = state.index === state.game.claims.length - 1;
    $("progress").textContent = "Claim " + (state.index + 1) + " of " + state.game.claims.length;
    $("claim-text").textContent = c.ai_says;
    $("confidence-label").textContent = "Confidence: " + c.confidence + "%";
    $("confidence-fill").style.width = Math.max(0, Math.min(100, c.confidence)) + "%";

    $("choose").hidden = state.step !== "choose";
    $("evidence").hidden = state.step !== "evidence";
    $("next").hidden = state.step !== "solved";
    $("next").textContent = last ? "Finish the case" : "Next claim";
    $("hint-area").hidden = state.step === "solved";

    renderHints();
    renderClues();
  }

  function renderHints() {
    const list = $("hints");
    list.replaceChildren();
    for (const h of state.hints) {
      const li = document.createElement("li");
      li.textContent = h;
      list.append(li);
    }
    const more = state.hints.length < claim().hint_count;
    const btn = $("hint");
    btn.textContent = more ? "Hint" : "No more hints";
    // aria-disabled, not disabled: the button keeps keyboard focus.
    btn.setAttribute("aria-disabled", String(!more));
  }

  // Clue cards are always visible. While the child picks the proof, they
  // become buttons. They are rebuilt only when that changes, so focus stays.
  let cluesAreButtons = null;

  function renderClues() {
    const asButtons = state.step === "evidence";
    if (asButtons === cluesAreButtons) {
      return;
    }
    cluesAreButtons = asButtons;
    const list = $("clues");
    list.replaceChildren();
    state.game.clues.forEach(function (cl, i) {
      const li = document.createElement("li");
      const card = document.createElement(asButtons ? "button" : "div");
      card.className = "clue";
      if (asButtons) {
        card.type = "button";
        card.dataset.clue = cl.id;
      }
      const title = document.createElement("span");
      title.className = "clue-title";
      title.textContent = i + 1 + ". " + cl.title;
      const text = document.createElement("span");
      text.className = "clue-text";
      text.textContent = cl.text;
      card.append(title, text);
      li.append(card);
      list.append(li);
    });
  }

  function firstClueButton() {
    return $("clues").querySelector("button");
  }

  // Actions

  function chooseVerdict(verdict) {
    if (verdict === "need_to_check") {
      sendVerdict(verdict, "");
      return;
    }
    state.verdict = verdict;
    state.step = "evidence";
    setFeedback("", "");
    renderClaim();
    firstClueButton().focus();
  }

  async function sendVerdict(verdict, evidence) {
    if (state.busy) {
      return;
    }
    state.busy = true;
    const body = { verdict: verdict };
    if (evidence) {
      body.evidence = evidence;
    }
    try {
      const out = await api("POST", "/claims/" + encodeURIComponent(claim().id) + "/verdict", body);
      setFeedback(out.feedback, out.explain);
      if (out.result === "solved") {
        state.score += out.points;
        state.step = "solved";
        renderClaim();
        $("next").focus();
      } else if (out.result === "need_evidence") {
        // Right answer, other clue: the child stays on the clue cards.
        state.step = "evidence";
        renderClaim();
      } else {
        // "Not yet": back to the three answers. Nothing is lost.
        state.step = "choose";
        renderClaim();
        $("choose").querySelector("button").focus();
      }
    } catch (err) {
      setFeedback("Something went wrong. Please try again.", "");
    } finally {
      state.busy = false;
    }
  }

  async function showHint() {
    if (state.busy || state.hints.length >= claim().hint_count) {
      return;
    }
    state.busy = true;
    const n = state.hints.length + 1;
    try {
      const out = await api("GET", "/claims/" + encodeURIComponent(claim().id) + "/hints/" + n);
      state.hints.push(out.hint);
      renderHints();
    } catch (err) {
      setFeedback("Something went wrong. Please try again.", "");
    } finally {
      state.busy = false;
    }
  }

  function nextClaim() {
    state.index++;
    if (state.index >= state.game.claims.length) {
      showEnd();
    } else {
      showClaim();
    }
  }

  // Read aloud, with the browser's own speech and its default voice.

  const canRead = "speechSynthesis" in window && "SpeechSynthesisUtterance" in window;

  function textToRead() {
    if (!$("screen-start").hidden) {
      return [state.game.title, state.game.intro];
    }
    if (!$("screen-end").hidden) {
      return [$("end-title").textContent, $("score").textContent, $("screen-end").querySelector(".remember").textContent];
    }
    if (!$("screen-claim").hidden) {
      const parts = [$("progress").textContent + ".", "SWARM says: " + claim().ai_says, $("confidence-label").textContent + "."];
      if (state.step === "choose") {
        parts.push("Is SWARM right? Correct, Mistake, or Need to check?");
      } else if (state.step === "evidence") {
        parts.push("Tap the clue that proves it.");
      }
      if (state.step !== "solved" && state.hints.length > 0) {
        parts.push("Hint: " + state.hints[state.hints.length - 1]);
      }
      parts.push($("feedback-text").textContent, $("feedback-why").textContent);
      return parts;
    }
    return [$("loading-text").textContent];
  }

  function readAloud() {
    speechSynthesis.cancel();
    const u = new SpeechSynthesisUtterance(textToRead().filter(Boolean).join(" "));
    u.lang = document.documentElement.lang;
    speechSynthesis.speak(u);
  }

  function stopReading() {
    if (canRead) {
      speechSynthesis.cancel();
    }
  }

  // Start

  function bind() {
    $("start").addEventListener("click", showClaim);
    $("again").addEventListener("click", showStart);
    $("next").addEventListener("click", nextClaim);
    $("hint").addEventListener("click", showHint);
    $("change-answer").addEventListener("click", function () {
      state.step = "choose";
      setFeedback("", "");
      renderClaim();
      $("choose").querySelector("button").focus();
    });
    $("choose").addEventListener("click", function (e) {
      const btn = e.target.closest("button[data-verdict]");
      if (btn) {
        chooseVerdict(btn.dataset.verdict);
      }
    });
    $("clues").addEventListener("click", function (e) {
      const btn = e.target.closest("button[data-clue]");
      if (btn && state.step === "evidence") {
        sendVerdict(state.verdict, btn.dataset.clue);
      }
    });
    if (canRead) {
      $("read-aloud").hidden = false;
      $("read-aloud").addEventListener("click", readAloud);
    }
  }

  async function load() {
    bind();
    try {
      state.game = await api("GET", "/case");
      showStart();
    } catch (err) {
      $("loading-text").textContent = "The case could not be loaded. Please reload the page.";
    }
  }

  load();
})();
