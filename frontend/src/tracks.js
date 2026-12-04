import { useCallback, useSyncExternalStore } from "react";
import { completionMark } from "./completion";
import { getStepProgress, hasSteps, useStepProgress } from "./steps";

export const MAIN_TRACK = "principale";
export const ADVANCED_TRACK = "avancee";

const TRACK_KEY = "manta-track-";
const OFFERED_KEY = "manta-track-offered-";
const STARTED_KEY = "manta-track-started-";
const CHANGE_EVENT = "manta-track-change";

const views = new WeakMap();

export const hasAdvancedTrack = (project) => Boolean(project?.advanced);

export const advancedTrackId = (project) => `${project.id}-avance`;

export function advancedTrack(project) {
  let view = views.get(project);
  if (!view) {
    const { advanced, ...base } = project;
    view = {
      ...base,
      steps: undefined,
      expected: undefined,
      goldenExpected: undefined,
      ...advanced,
      id: advancedTrackId(project),
      hints:
        advanced.hints ?? advanced.steps?.flatMap((step) => step.hints ?? []),
      track: ADVANCED_TRACK,
      parent: project,
    };
    views.set(project, view);
  }
  return view;
}

export function isTrackComplete(project, progress = getStepProgress(project)) {
  if (hasSteps(project)) {
    return Boolean(progress?.steps.every((step) => step.state === "passed"));
  }
  const mark = completionMark(project.id);
  return mark === "gold" || (mark === true && project.goldenExpected == null);
}

function subscribe(callback) {
  window.addEventListener(CHANGE_EVENT, callback);
  window.addEventListener("storage", callback);
  return () => {
    window.removeEventListener(CHANGE_EVENT, callback);
    window.removeEventListener("storage", callback);
  };
}

function store(key, value) {
  if (value == null) localStorage.removeItem(key);
  else localStorage.setItem(key, value);
  window.dispatchEvent(new Event(CHANGE_EVENT));
}

export function takeStarterCode(project) {
  const key = STARTED_KEY + project.id;
  if (localStorage.getItem(key)) return null;
  localStorage.setItem(key, "1");
  return project.advanced?.starterCode ?? null;
}

export function useTrack(project) {
  const enabled = hasAdvancedTrack(project);
  const progress = useStepProgress(project);
  const chosen = useSyncExternalStore(subscribe, () =>
    enabled ? localStorage.getItem(TRACK_KEY + project.id) : null,
  );
  const offered = useSyncExternalStore(subscribe, () =>
    enabled ? localStorage.getItem(OFFERED_KEY + project.id) : null,
  );
  const unlocked = enabled && isTrackComplete(project, progress);
  const track =
    unlocked && chosen === ADVANCED_TRACK ? ADVANCED_TRACK : MAIN_TRACK;

  const setTrack = useCallback(
    (next) =>
      store(
        TRACK_KEY + project.id,
        next === ADVANCED_TRACK ? ADVANCED_TRACK : null,
      ),
    [project.id],
  );
  const dismissOffer = useCallback(
    () => store(OFFERED_KEY + project.id, "1"),
    [project.id],
  );

  return {
    enabled,
    unlocked,
    track,
    view: track === ADVANCED_TRACK ? advancedTrack(project) : project,
    offer: unlocked && track === MAIN_TRACK && !offered,
    setTrack,
    dismissOffer,
  };
}
