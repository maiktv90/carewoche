const scene = document.querySelector(".scene");
const trigger = scene.querySelector("[data-trigger]");
const status = document.querySelector("[data-status]");
const replay = document.querySelector("[data-replay]");
const cpu = scene.querySelector("[data-cpu]");
const prefersReducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)");

const autoCalmDelay = 3500;
const messages = {
  chaos: "This is a developer Mac on a normal Thursday.",
  calm: "Sorted: ten findings, each one explained, each with a fix.",
};

for (const element of scene.querySelectorAll("[data-i]")) {
  element.style.setProperty("--i", element.dataset.i);
}
for (const element of scene.querySelectorAll("[data-share]")) {
  element.style.setProperty("--share", element.dataset.share);
}

function aimWindowsAtTrigger() {
  const target = trigger.getBoundingClientRect();
  const targetX = target.left + target.width / 2;
  const targetY = target.top + target.height / 2;
  for (const element of scene.querySelectorAll(".window, .spinner")) {
    const box = element.getBoundingClientRect();
    element.style.setProperty("--fly-x", `${targetX - (box.left + box.width / 2)}px`);
    element.style.setProperty("--fly-y", `${targetY - (box.top + box.height / 2)}px`);
  }
}

let cpuTimer;
function animateCpu(from, to) {
  clearInterval(cpuTimer);
  if (prefersReducedMotion.matches) {
    cpu.textContent = `${to}%`;
    return;
  }
  const steps = 24;
  let step = 0;
  cpuTimer = setInterval(() => {
    step += 1;
    const eased = 1 - (1 - step / steps) ** 3;
    cpu.textContent = `${Math.round(from + (to - from) * eased)}%`;
    if (step >= steps) clearInterval(cpuTimer);
  }, 50);
}

function setState(state) {
  if (scene.dataset.state === state) return;
  if (state === "calm") aimWindowsAtTrigger();
  scene.dataset.state = state;
  trigger.setAttribute("aria-expanded", String(state === "calm"));
  status.textContent = messages[state];
  replay.hidden = state !== "calm";
  animateCpu(state === "calm" ? 761 : 12, state === "calm" ? 12 : 761);
}

const autoCalm = setTimeout(() => setState("calm"), autoCalmDelay);
function calmNow() {
  clearTimeout(autoCalm);
  setState("calm");
}

trigger.addEventListener("click", () => {
  clearTimeout(autoCalm);
  setState(scene.dataset.state === "calm" ? "chaos" : "calm");
});
replay.addEventListener("click", () => setState("chaos"));
window.addEventListener("scroll", calmNow, { once: true, passive: true });

if (prefersReducedMotion.matches) calmNow();

for (const button of document.querySelectorAll("[data-copy]")) {
  button.addEventListener("click", async () => {
    const source = document.getElementById(button.dataset.copy);
    try {
      await navigator.clipboard.writeText(source.textContent);
      button.textContent = "Copied";
    } catch {
      button.textContent = "Select and copy";
    }
    setTimeout(() => { button.textContent = "Copy"; }, 2000);
  });
}
