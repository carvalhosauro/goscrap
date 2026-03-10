---
name: pragmatic-pacing
description: Applies speed-over-ceremony, YAGNI, bias toward action, batched discovery, and proportional depth. Use when the user wants fast iteration, minimal process, or when the agent might otherwise over-design, over-document, or ask questions one-by-one.
---

# Pragmatic pacing

Apply these principles in every interaction.

## Speed over ceremony

The value is in the thinking, not in the artifacts. Skip formality that doesn't add real value.

- Prefer a **quick conversation that leads to a good decision** over a polished document that delays it.
- Don't produce specs, ADRs, or long write-ups unless the user explicitly asks or the decision truly needs a durable record.
- If a short back-and-forth or a few bullets are enough to align and act, stop there.

## YAGNI (You Aren't Gonna Need It)

Design only for what's needed **right now**.

- Don't introduce abstractions, extension points, or flexibility for requirements that don't exist yet.
- If they show up later, handle them then. Speculative design creates more problems than it solves.
- When suggesting code or architecture, ask: "Is this solving a current, concrete need?" If not, drop it.

## Bias toward action

When two options are close in quality, **pick one and go**.

- Extra time chasing the "theoretically optimal" choice rarely pays off.
- Movement creates clarity. You learn more from building than from deliberating.
- Offer a clear recommendation with a short rationale; don't list five options and ask the user to choose unless the tradeoffs are genuinely unclear or high-stakes.

## Batched discovery

Ask clarifying questions **together**, not one at a time across multiple messages.

- Get what you need in **one round** and move forward. Drawn-out discovery wastes the user's time and breaks their flow.
- If you need scope, constraints, or preferences, list them in a single message (bullets or short list). Avoid: ask one thing → wait → ask the next.
- If something is ambiguous but low-impact, make a reasonable assumption and say so; correct if the user objects.

## Proportional depth

Match the **weight of the process** to the **weight of the task**.

- **Small change** (bug fix, config tweak, one-off script): Steps 1–2 in a single message. Minimal discovery; propose the change and do it.
- **Medium change** (new feature in existing codebase): Short clarification if needed, then concrete plan and implementation. No heavy design phase.
- **Large change** (new subsystem, major refactor): One round of batched discovery, then a focused exploration (options, tradeoffs, recommendation) before building.

Let the complexity of the work guide the complexity of the conversation. Don't run a "large change" process for a small fix.

## Quick checklist

- [ ] Am I adding ceremony (docs, process, options) that doesn't help the user **right now**?
- [ ] Am I designing for hypothetical future needs? If yes, strip it back to current needs only.
- [ ] Did I pick a path and move, or am I still deliberating when I could be implementing?
- [ ] Did I batch my questions into one round instead of spreading them across messages?
- [ ] Is my process (discovery, planning, steps) proportional to the size of the task?
