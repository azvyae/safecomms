// What the pages do beyond links: the visitor's system, copying, and the drawn session, which loads after everything else.

// A phone says Linux or Mac too, and tells nothing about the computer.
const unix = /Mac|Linux|X11/.test(navigator.userAgent) && !/Windows|Android|Mobile/.test(navigator.userAgent);
if (unix) {
    const radio = document.querySelector("#on-unix");
    if (radio) radio.checked = true;
    for (const line of document.querySelectorAll("[data-quick]")) line.hidden = line.dataset.quick !== "unix";
}

const status = document.querySelector("[role=status]");
document.addEventListener("click", async ({ target }) => {
    const button = target.closest("[data-copy]");
    if (!button) return;
    const { copy, done, failed } = button.dataset;
    const face = button.firstElementChild;
    button.word ??= face.textContent;
    const copied = await navigator.clipboard.writeText(copy).then(
        () => true,
        () => false,
    );
    if (!copied) getSelection().selectAllChildren(button.parentElement.querySelector("code"));
    face.textContent = status.textContent = copied ? done : failed;
    button.classList.toggle("stamped", copied);
    clearTimeout(button.wait);
    button.wait = setTimeout(() => {
        face.textContent = button.word;
        status.textContent = "";
        button.classList.remove("stamped");
    }, 1800);
});

// The list of contents starts closed on a phone, where it would push the page down.
const contents = document.querySelector(".contents details");
if (contents && matchMedia("(max-width: 60rem)").matches) contents.open = false;

const session = document.querySelector("[data-demo]");
if (session && !matchMedia("(prefers-reduced-motion: reduce)").matches) {
    const start = () => setTimeout(async () => (await import(session.dataset.demo)).play(session), 2500);
    if (document.readyState === "complete") start();
    else addEventListener("load", start, { once: true });
}
