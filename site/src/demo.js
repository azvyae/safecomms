// Plays the drawn session: it starts from the frame that stands still, burns it, and meets again.
import { gsap } from "gsap";

export function play(session) {
    const all = (selector) => session.querySelectorAll(selector);
    const each = (selector, act) => {
        for (const side of all(".screen"))
            act(side.querySelectorAll(selector), side.classList.contains("b") ? 0.12 : 0);
    };
    const lines = ".open .line:not(.prompt)";
    const bars = `${lines} .bar`;
    const meet = 5;
    const loop = gsap.timeline({ paused: true, repeat: -1, repeatDelay: 5, defaults: { ease: "none" } });

    // Someone types /burn; both screens are struck out and the server forgets.
    loop.to({}, { duration: 0.5, onUpdate: type("/burn") }, 0.4).addLabel("burn", "+=0.45");
    each(bars, (found, late) => {
        loop.set(found, { transformOrigin: "0 50%" }, "burn").fromTo(
            found,
            { scaleX: 0 },
            { scaleX: 1, duration: 0.32, ease: "expo.out", stagger: 0.045 },
            `burn+=${late}`,
        );
    });
    loop.addLabel("gone", "+=0.7")
        .set(all(`${lines} > :not(.bar), .prompt`), { visibility: "hidden" }, "gone")
        .set(all(bars), { transformOrigin: "100% 50%" }, "gone")
        .to(all(bars), { scaleX: 0, duration: 0.3, ease: "power3.in", stagger: { amount: 0.25 } }, "gone")
        .set(
            all(".wire .w-channel span, .wire .w-address span, .wire .w-frames span, .wire .w-status span"),
            { autoAlpha: 0 },
            "gone+=0.3",
        )
        .set(all(".open"), { visibility: "hidden" })
        .set(all(".over"), { visibility: "visible" })
        .set({}, {}, "+=1.8")

        // Both type the same words.
        .set(all(".over"), { visibility: "hidden" })
        .set(all(".typed"), { textContent: "" })
        .set(all(".left"), { textContent: "30" })
        .set(all(".words .meet, .words .ticks, .words .wait"), { visibility: "hidden" })
        .set(all(".words li span"), { visibility: "hidden" })
        .set(all(".words .ticks i"), { opacity: 1 })
        .set(all(".words"), { visibility: "visible" })
        .addLabel("words", "+=0.2");
    each(".words li span", (found, late) =>
        loop.set(found, { visibility: "visible", stagger: 0.13 }, `words+=${late * 6}`),
    );

    // The first one is waiting, the other arrives a few seconds later.
    loop.addLabel("meet", "+=0.5").set(
        all(".a .meet, .a .ticks, .a .wait, .w-channel span, .w-address span:first-child"),
        { autoAlpha: 1 },
        "meet",
    );
    for (let second = 1; second <= meet; second++)
        loop.set(all(".left"), { textContent: String(30 - second) }, `meet+=${second * 0.8}`).set(
            all(`.ticks i:nth-last-child(${second})`),
            { opacity: 0.2 },
            `meet+=${second * 0.8}`,
        );
    loop.set(
        all(".b .meet, .b .ticks, .w-address span:last-child"),
        { autoAlpha: 1 },
        `meet+=${meet * 0.8 - 0.5}`,
    )
        .set(all(".w-frames span"), { autoAlpha: 1 }, `meet+=${meet * 0.8 + 0.3}`)

        // The channel opens, and the lines come one by one.
        .addLabel("open", `meet+=${meet * 0.8 + 0.7}`)
        .set(all(`${lines}`), { visibility: "hidden" }, "open")
        .set(all(`${lines} > :not(.bar), .prompt`), { visibility: "inherit" }, "open")
        .set(all(".words"), { visibility: "hidden" }, "open")
        .set(all(".words *"), { clearProps: "visibility" }, "open")
        .set(all(".open"), { visibility: "visible" }, "open")
        .set(all(".status, .open .seal"), { visibility: "inherit" }, "open")
        .set(all(".w-status span"), { autoAlpha: 1 }, "open+=0.5");
    const talk = [1.4, 3, 4.6, 5.9, 7.4, 8.8];
    each(".said, .shot", (found, late) => {
        talk.forEach((at, i) => {
            loop.set(found[i], { visibility: "inherit" }, `open+=${at + late}`);
        });
    });

    function type(word) {
        return function () {
            const typed = session.querySelector(".a .typed");
            typed.textContent = word.slice(0, Math.round(this.progress() * word.length));
        };
    }

    const button = session.querySelector(".pause");
    let wanted = true;
    let seen = false;
    const settle = () => loop.paused(!(wanted && seen));
    button.hidden = false;
    button.addEventListener("click", () => {
        wanted = !wanted;
        button.textContent = wanted ? button.dataset.pause : button.dataset.play;
        settle();
    });
    new IntersectionObserver(([entry]) => {
        seen = entry.isIntersecting;
        settle();
    }).observe(session);
}
