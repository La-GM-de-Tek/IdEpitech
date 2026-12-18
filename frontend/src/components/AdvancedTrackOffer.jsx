import { useEffect, useRef } from "react";
import { createPortal } from "react-dom";
import Icon from "./Icon";

const COLORS = [
  "var(--gold)",
  "var(--accent)",
  "var(--success)",
  "var(--danger)",
  "#7cc4ff",
  "#c77dff",
];

const CONFETTI = Array.from({ length: 40 }, (_, i) => ({
  "--x": `${(i * 37) % 100}%`,
  "--delay": `${(i % 10) * 0.11}s`,
  "--duration": `${2.4 + (i % 5) * 0.35}s`,
  "--drift": `${((i * 53) % 90) - 45}px`,
  "--turn": `${(i % 2 ? 1 : -1) * (360 + ((i * 47) % 360))}deg`,
  background: COLORS[i % COLORS.length],
}));

export default function AdvancedTrackOffer({ project, onAccept, onClose }) {
  const dialogRef = useRef(null);

  useEffect(() => {
    dialogRef.current?.focus();
    const onKeyDown = (event) => {
      if (event.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [onClose]);

  return createPortal(
    <div className="overlay overflow-hidden" onPointerDown={onClose}>
      <div className="confetti" aria-hidden="true">
        {CONFETTI.map((style, index) => (
          <span key={index} style={style} />
        ))}
      </div>
      <div
        ref={dialogRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby="advanced-offer-title"
        aria-describedby="advanced-offer-text"
        tabIndex={-1}
        onPointerDown={(event) => event.stopPropagation()}
        className="dialog advanced-offer relative max-w-md p-6 text-center outline-none"
      >
        <span className="advanced-offer-badge">
          <Icon name="trophy" size={30} />
        </span>
        <p className="text-xs font-bold tracking-[0.14em] text-[var(--gold)]">
          SUJET TERMINÉ À 100 %
        </p>
        <h2
          id="advanced-offer-title"
          className="mt-1 text-xl font-bold text-[var(--text)]"
          style={{ fontFamily: "var(--font-display)" }}
        >
          Bravo, tu as tout validé !
        </h2>
        <div
          id="advanced-offer-text"
          className="mt-3 flex flex-col gap-3 text-sm leading-relaxed text-[var(--text-muted)]"
        >
          <p>
            Toutes les étapes et tous les bonus de{" "}
            <strong className="text-[var(--text)]">{project.name}</strong> sont
            réussis. {project.advanced.pitch}
          </p>
          <p
            className="callout px-3 py-2 text-[0.8125rem]"
            style={{ "--tone": "var(--gold)" }}
          >
            Ton code est conservé : tu repars de là où tu en es, avec un nouveau
            sujet et de nouvelles étapes.
          </p>
        </div>
        <div className="mt-5 flex flex-col-reverse justify-center gap-2 sm:flex-row">
          <button type="button" onClick={onClose} className="btn btn-ghost">
            Plus tard
          </button>
          <button type="button" onClick={onAccept} className="btn btn-primary">
            Passer à la piste avancée
            <Icon name="arrowRight" size={14} />
          </button>
        </div>
        <p className="mt-3 text-[0.6875rem] text-[var(--text-faint)]">
          Tu pourras y aller à tout moment avec le bouton « Avancée », à côté
          des étapes.
        </p>
      </div>
    </div>,
    document.body,
  );
}
