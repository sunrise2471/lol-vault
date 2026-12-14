(() => {
  "use strict";

  // The gallery list is read-only data: bundled samples from settings.json and
  // the paged upload list from /api/snapshots. Owning it here keeps app.js free
  // of fetch/cursor bookkeeping and leaves one place for list mutations.
  const toProfile = (window.LVCore || {}).toProfile || ((value) => value);

  const MAX_PAGES = 10;
  let hooks = { onSuccess() {}, onFailure() {} };

  let sampleProfiles = [];
  let uploadedProfiles = [];
  let updatedAt = "";
  let samplesLoaded = false;
  let uploadsFailed = false;
  let uploadsComplete = false;
  let uploadsPromise = null;

  function allProfiles() {
    return [...uploadedProfiles, ...sampleProfiles];
  }

  function fetchSignal() {
    return typeof AbortSignal !== "undefined" && AbortSignal.timeout
      ? AbortSignal.timeout(8000)
      : undefined;
  }

  async function loadSamples() {
    try {
      const response = await fetch("data/settings.json", { cache: "no-store", signal: fetchSignal() });
      if (!response.ok) throw new Error("HTTP " + response.status);
      const data = await response.json();
      sampleProfiles = (data.profiles || []).map((profile) => ({ ...profile, source: "sample" }));
      updatedAt = data.updatedAt || "";
      samplesLoaded = true;
    } catch {
      sampleProfiles = [];
    }
    return samplesLoaded;
  }

  // One list request at a time; complete=false means a stale cursor or
  // MAX_PAGES cut it short, so a deep link is not missing from a partial list.
  function loadUploads() {
    if (uploadsPromise) return uploadsPromise;
    uploadsPromise = (async () => {
      let complete = true;
      try {
        const items = [];
        const seen = new Set();
        let cursor = "";
        for (let page = 0; page < MAX_PAGES; page += 1) {
          const params = new URLSearchParams({ limit: "1000" });
          if (cursor) params.set("cursor", cursor);
          const response = await fetch(`api/snapshots?${params}`, { cache: "no-store", signal: fetchSignal() });
          // Keep the pages already loaded when a cursor goes stale.
          if (response.status === 400 && cursor) break;
          if (!response.ok) throw new Error("HTTP " + response.status);
          const data = await response.json();
          items.push(...(data.snapshots || []));
          cursor = data.nextCursor || "";
          if (!cursor || seen.has(cursor)) break;
          seen.add(cursor);
        }
        if (cursor) complete = false;
        items.sort((a, b) => String(b.createdAt || "").localeCompare(String(a.createdAt || "")));
        uploadedProfiles = items.map(toProfile);
        uploadsFailed = false;
        uploadsComplete = complete;
        hooks.onSuccess();
        return { ok: true, complete };
      } catch {
        // A transient failure must not replace a gallery already on screen.
        uploadsFailed = true;
        uploadsComplete = false;
        hooks.onFailure(uploadedProfiles.length === 0);
        return { ok: false, complete: false };
      } finally {
        uploadsPromise = null;
      }
    })();
    return uploadsPromise;
  }

  // KV is eventually consistent: add the uploaded profile now, then let
  // loadUploads replace the list with the server's metadata. addUpload de-dupes
  // by id, so re-adding after a slow refresh cannot create two cards.
  function addUpload(profile) {
    uploadedProfiles = [profile, ...uploadedProfiles.filter((item) => item.id !== profile.id)];
  }

  function removeUpload(id) {
    uploadedProfiles = uploadedProfiles.filter((profile) => profile.id !== id);
  }

  function hasUpload(id) {
    return uploadedProfiles.some((profile) => profile.id === id);
  }

  window.LVData = {
    // The gallery status banner belongs to the upload modal; app.js injects it
    // so this module stays independent of the UI components.
    configure(nextHooks) {
      hooks = nextHooks || { onSuccess() {}, onFailure() {} };
    },
    allProfiles,
    samples: () => sampleProfiles,
    uploads: () => uploadedProfiles,
    updatedAt: () => updatedAt,
    samplesLoaded: () => samplesLoaded,
    uploadsFailed: () => uploadsFailed,
    uploadsComplete: () => uploadsComplete,
    loadSamples,
    loadUploads,
    addUpload,
    removeUpload,
    hasUpload,
  };
})();
