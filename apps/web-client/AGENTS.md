# AGENTS.md

# Web Design, UI/UX & Frontend Engineering Rules

This document defines the standards for building high-quality web interfaces in this repository.

The goal is to produce websites and applications that look **deliberately designed, production-ready, responsive, accessible, performant, and visually coherent**.

Do not produce generic AI-generated interfaces.

Do not add visual effects simply because they are available.

Design decisions must have a purpose.

---

# 1. Default Technology Stack

Unless the project explicitly specifies another stack, prefer:

## Framework

- Next.js
- React
- TypeScript

## Styling

- Tailwind CSS
- CSS variables
- CSS Modules only when appropriate

## UI Components

- shadcn/ui
- Radix UI

## Icons

- Lucide
- Phosphor
- Tabler

## Animation

- Motion
- GSAP
- GSAP ScrollTrigger
- Lenis

## 3D

- Three.js
- React Three Fiber
- Drei
- Spline

## Forms

- React Hook Form
- Zod

## Charts

- Recharts
- Tremor
- Nivo
- Apache ECharts

---

# 2. Design Research Is Required

Before implementing a significant new page or redesigning an existing page, perform design research.

Do not immediately start writing JSX.

First identify:

1. What type of interface is being built.
2. Who the user is.
3. What the primary user action is.
4. What information is most important.
5. What visual style fits the product.
6. What existing products have solved similar problems.

Examples:

- SaaS dashboard
- AI application
- education platform
- fintech application
- e-commerce
- marketplace
- analytics dashboard
- landing page
- portfolio
- documentation
- onboarding
- authentication
- settings
- pricing
- checkout

---

# 3. Reference Websites

Use these websites as design references.

Do not copy them verbatim.

Study their:

- layout
- typography
- spacing
- navigation
- information hierarchy
- components
- interactions
- animations
- responsive behavior
- content structure
- visual language

---

## 3.1 Product & SaaS References

### Linear

https://linear.app/

Study:

- SaaS landing pages
- typography
- dark interfaces
- product storytelling
- subtle motion
- spacing
- visual hierarchy

### Vercel

https://vercel.com/

Study:

- minimal interfaces
- developer-focused UX
- typography
- responsive layouts
- technical product presentation

### Stripe

https://stripe.com/

Study:

- complex information architecture
- pricing
- documentation
- developer UX
- navigation
- enterprise SaaS

### Raycast

https://www.raycast.com/

Study:

- dark interfaces
- product marketing
- gradients
- animation
- application screenshots

### Framer

https://www.framer.com/

Study:

- interactive landing pages
- animation
- visual storytelling
- product presentation

### Notion

https://www.notion.com/

Study:

- SaaS UX
- onboarding
- navigation
- workspace design
- information hierarchy

### Figma

https://www.figma.com/

Study:

- product marketing
- collaborative-product UX
- navigation
- visual hierarchy

### GitHub

https://github.com/

Study:

- developer dashboards
- complex navigation
- tables
- forms
- settings
- activity feeds

### Slack

https://slack.com/

Study:

- collaboration UX
- navigation
- product marketing
- onboarding

---

# 4. Product UX Reference Libraries

These are especially important when building actual applications.

## Mobbin

https://mobbin.com/

Use for:

- onboarding
- login
- signup
- dashboards
- search
- filtering
- checkout
- settings
- mobile navigation
- SaaS workflows

## Page Flows

https://pageflows.com/

Use for:

- complete user flows
- onboarding
- authentication
- checkout
- subscription flows
- product workflows

## UX Archive

https://www.uxarchive.com/

Use for:

- mobile UX
- navigation
- user journeys
- interaction patterns

---

# 5. Landing Page Inspiration

## Awwwards

https://www.awwwards.com/

Use for:

- premium websites
- animation
- creative layouts
- typography
- storytelling
- interaction design

## Godly

https://godly.website/

Use for:

- modern landing pages
- contemporary SaaS
- typography
- layout inspiration
- interactions

## Land-book

https://land-book.com/

Use for:

- landing pages
- SaaS
- startups
- product marketing

## Lapa Ninja

https://www.lapa.ninja/

Use for:

- landing page sections
- hero sections
- pricing
- testimonials
- CTA sections

## SiteInspire

https://www.siteinspire.com/

Use for:

- curated web design
- layout
- typography
- navigation
- visual direction

## One Page Love

https://onepagelove.com/

Use for:

- landing pages
- single-page websites
- marketing layouts

## CSS Design Awards

https://www.cssdesignawards.com/

Use for:

- experimental interfaces
- animation
- creative direction

---

# 6. UI Design Inspiration

## Dribbble

https://dribbble.com/

Use for:

- UI concepts
- visual exploration
- component ideas
- dashboards
- mobile screens

IMPORTANT:

Dribbble designs are often concepts rather than production-ready interfaces.

Do not blindly reproduce them.

Prioritize usability over visual novelty.

## Behance

https://www.behance.net/

Use for:

- branding
- design systems
- product concepts
- visual identity
- UI/UX case studies

## Collect UI

https://collectui.com/

Use for:

- component inspiration
- form design
- dashboards
- mobile UI
- interaction concepts

## UIverse

https://uiverse.io/

Use for:

- buttons
- inputs
- toggles
- loaders
- CSS effects

Use these sparingly.

---

# 7. Component Libraries

## shadcn/ui

https://ui.shadcn.com/

Use as the primary component foundation.

Before creating a custom component, check whether shadcn/ui already provides the required primitive.

Common components:

- Button
- Dialog
- Sheet
- Dropdown
- Select
- Tabs
- Tooltip
- Popover
- Command
- Table
- Card
- Form
- Input
- Checkbox
- Radio Group
- Switch

## Radix UI

https://www.radix-ui.com/

Use for accessible low-level primitives.

## Aceternity UI

https://ui.aceternity.com/

Use for:

- sophisticated landing-page components
- animated sections
- visual effects

Do not use every effect on every page.

## Magic UI

https://magicui.design/

Use for:

- animated components
- marketing pages
- visual interactions

## Origin UI

https://originui.com/

Use for:

- polished application components
- forms
- dashboards
- shadcn-compatible patterns

---

# 8. Animation References & Libraries

## Motion

https://motion.dev/

Use for:

- UI transitions
- hover interactions
- dialogs
- layout animations
- page transitions
- micro-interactions

This should be the default animation library for normal React UI animation.

---

## GSAP

https://gsap.com/

Use for:

- complex timelines
- cinematic animation
- advanced transitions
- SVG animation
- scroll interactions
- complex landing pages

---

## GSAP ScrollTrigger

https://gsap.com/docs/v3/Plugins/ScrollTrigger/

Use for:

- scroll-driven animation
- pinned sections
- product storytelling
- parallax
- progressive reveals

---

## Lenis

https://lenis.darkroom.engineering/

Use when smooth scrolling materially improves the experience.

Do not add smooth scrolling automatically.

---

## Lottie

https://lottiefiles.com/

Use for:

- onboarding
- success states
- illustrations
- lightweight animations

---

## Rive

https://rive.app/

Use for:

- interactive illustrations
- state-driven animations
- interactive product graphics

---

# 9. 3D & WebGL

## Three.js

https://threejs.org/

Use for:

- 3D product visualization
- interactive environments
- immersive experiences
- WebGL graphics

Do not use Three.js simply to make a normal SaaS dashboard look "cool."

---

## React Three Fiber

https://r3f.docs.pmnd.rs/

Use when integrating Three.js into React.

---

## Drei

https://github.com/pmndrs/drei

Use as a helper library for React Three Fiber.

---

## Spline

https://spline.design/

Use when an interactive 3D asset is useful but manually building the scene would be unnecessary.

---

# 10. Icons

## Lucide

https://lucide.dev/

Preferred default icon library.

## Phosphor

https://phosphoricons.com/

Alternative icon system.

## Tabler

https://tabler.io/icons

Alternative icon system.

## Heroicons

https://heroicons.com/

Alternative for Tailwind-based interfaces.

Use one consistent icon family.

Do not mix five icon families in the same application.

---

# 11. Typography

## Google Fonts

https://fonts.google.com/

## Fontsource

https://fontsource.org/

Study:

- font pairing
- weights
- line height
- letter spacing
- hierarchy

Preferred fonts include:

- Geist
- Inter
- Manrope
- Plus Jakarta Sans
- DM Sans
- Instrument Sans
- Space Grotesk
- IBM Plex Sans

Do not automatically use Inter.

Choose typography according to the product's brand.

---

# 12. Backgrounds & Visual Assets

## Haikei

https://haikei.app/

Useful for:

- waves
- blobs
- gradients
- geometric SVG backgrounds

## BGJar

https://bgjar.com/

Useful for SVG backgrounds.

## unDraw

https://undraw.co/

Illustrations.

## Storyset

https://storyset.com/

Illustrations and animated illustrations.

## Blush

https://blush.design/

Illustrations and customizable artwork.

## Icons8

https://icons8.com/

Icons and visual assets.

---

# 13. Charts & Data Visualization

## Recharts

https://recharts.org/

Default choice for straightforward React charts.

## Tremor

https://www.tremor.so/

Excellent for dashboards.

## Nivo

https://nivo.rocks/

Advanced React data visualization.

## Apache ECharts

https://echarts.apache.org/

Use for complex visualization requirements.

Choose charts according to the data.

Do not use charts merely for decoration.

---

# 14. Forms

## React Hook Form

https://react-hook-form.com/

Preferred form state management.

## Zod

https://zod.dev/

Preferred schema validation.

Preferred combination:

```text
React Hook Form
        +
Zod
        +
shadcn/ui
```

---

# 15. Accessibility

## WCAG

https://www.w3.org/WAI/standards-guidelines/wcag/

## WAI-ARIA

https://www.w3.org/WAI/ARIA/

## axe

https://www.deque.com/axe/

Every interface must consider:

- keyboard navigation
- focus states
- semantic HTML
- color contrast
- screen readers
- reduced motion
- touch targets
- accessible labels

---

# 16. Performance

## Lighthouse

https://developer.chrome.com/docs/lighthouse/

## PageSpeed Insights

https://pagespeed.web.dev/

## WebPageTest

https://www.webpagetest.org/

Check:

- LCP
- INP
- CLS
- JavaScript bundle size
- image optimization
- font loading
- animation performance

---

# 17. SCREENSHOT-BASED DESIGN RESEARCH

This is a critical requirement.

When the development environment provides a browser, screenshot capability, browser automation, or visual inspection tools:

**Use them.**

Do not rely exclusively on textual descriptions of reference websites.

---

## 17.1 Reference Screenshot Workflow

Before implementing a major interface:

### Step 1 — Find references

Select approximately:

- 2–3 real products
- 1–2 design galleries
- 1–2 component references

depending on the complexity of the task.

---

### Step 2 — Open the references

Visit the actual websites.

Inspect the relevant pages.

Examples:

```text
Landing page
Pricing page
Dashboard
Authentication
Onboarding
Settings
Checkout
```

---

### Step 3 — Take screenshots

When screenshot functionality is available, capture relevant sections.

Capture:

- full page
- header
- hero
- navigation
- dashboard
- cards
- forms
- tables
- pricing
- mobile layout
- important animations at useful states

Screenshots should be taken at meaningful viewport sizes.

At minimum consider:

```text
375px
768px
1440px
```

---

### Step 4 — Analyze the screenshots

Do not simply imitate the screenshot.

Extract design principles.

Analyze:

```text
Typography
├── Font
├── Size
├── Weight
├── Line height
└── Letter spacing

Layout
├── Container width
├── Grid
├── Alignment
├── Section spacing
└── Responsive behavior

Components
├── Buttons
├── Cards
├── Forms
├── Navigation
└── Tables

Visual
├── Color
├── Borders
├── Radius
├── Shadows
└── Imagery

Motion
├── Entry animation
├── Hover
├── Scroll
└── Transitions
```

---

# 18. Screenshot Comparison

After implementing a major page, take a screenshot of the implementation when possible.

Compare:

```text
Reference
    ↓
Implementation
    ↓
Visual inspection
    ↓
Identify differences
    ↓
Refine
    ↓
Screenshot again
```

Pay particular attention to:

- spacing
- typography
- alignment
- section height
- content density
- responsive behavior
- visual hierarchy

Do not stop at the first implementation if obvious visual problems remain.

---

# 19. Visual Regression

When the project has an established UI, avoid accidentally degrading it.

Before major changes:

1. Capture the existing page.
2. Implement the change.
3. Capture the new page.
4. Compare visually.
5. Verify that unrelated sections did not regress.

If automated visual regression tooling exists in the project, use it.

---

# 20. DO NOT COPY

Reference websites are for inspiration and analysis.

Do not:

- copy source code
- copy proprietary assets
- reproduce entire pages exactly
- duplicate branding
- reproduce distinctive proprietary illustrations
- clone a company's website

Instead:

```text
Reference
    ↓
Extract design principles
    ↓
Adapt to project brand
    ↓
Create original implementation
```

---

# 21. Avoid Generic AI Patterns

Do NOT automatically produce:

```text
Huge gradient heading
        ↓
Three glowing cards
        ↓
Purple/blue gradient background
        ↓
Three statistics
        ↓
Random testimonials
        ↓
Huge rounded CTA
```

This pattern is overused.

Avoid:

- excessive gradients
- excessive glassmorphism
- random glowing objects
- floating blobs
- giant rounded cards
- excessive pills
- meaningless statistics
- unnecessary animated backgrounds
- excessive shadows
- excessive border radius
- decorative icons everywhere

---

# 22. Design System First

Before creating many components, establish:

```text
Colors
Typography
Spacing
Radius
Borders
Shadows
Container widths
Breakpoints
Motion
Iconography
```

Use design tokens.

Example:

```css
:root {
  --background: ...;
  --foreground: ...;
  --primary: ...;
  --secondary: ...;
  --muted: ...;
  --border: ...;
  --destructive: ...;
}
```

Avoid scattered arbitrary values.

---

# 23. Responsive Design

Every page must be tested conceptually or visually at:

```text
375px
768px
1024px
1440px
```

Consider:

- navigation
- typography
- spacing
- stacking
- image cropping
- tables
- cards
- dialogs
- forms
- touch targets

Do not simply shrink desktop layouts.

Mobile may require a different information architecture.

---

# 24. Animation Rules

Animation should communicate:

- state
- hierarchy
- continuity
- feedback
- navigation
- storytelling

Use:

```text
Simple UI animation
→ CSS / Motion

Complex animation
→ GSAP

Scroll storytelling
→ GSAP + ScrollTrigger

3D
→ Three.js / React Three Fiber

Interactive vector animation
→ Rive

Pre-rendered animation
→ Lottie
```

Do not use GSAP when Motion or CSS is sufficient.

Do not use Three.js when CSS is sufficient.

---

# 25. Reduced Motion

Respect:

```css
@media (prefers-reduced-motion: reduce) {
  /* reduce or disable non-essential animation */
}
```

Motion should never prevent users from comfortably using the application.

---

# 26. Loading, Empty & Error States

Every data-driven component should consider:

```text
Loading
Empty
Error
Success
```

Do not design only the happy path.

Example:

```text
Loading
→ skeleton

Empty
→ explanation + primary action

Error
→ useful message + retry

Success
→ content
```

---

# 27. Forms & Validation

Every important form must handle:

```text
Default
Focused
Filled
Invalid
Loading
Disabled
Success
```

Errors should appear close to the relevant field.

Use specific messages.

Avoid:

```text
Something went wrong.
```

when the actual problem can be communicated.

---

# 28. Buttons

Buttons must communicate hierarchy.

Use appropriately:

```text
Primary
Secondary
Outline
Ghost
Destructive
Link
```

Do not make every button primary.

A page should normally have one visually dominant primary action.

---

# 29. Accessibility States

Every interactive component should consider:

```text
Default
Hover
Focus
Active
Disabled
Loading
Error
Success
```

Keyboard interaction must work.

Do not create clickable `<div>` elements when a semantic `<button>` or `<a>` is appropriate.

---

# 30. Performance Rules

Prefer Server Components unless client-side behavior is required.

Do not add:

```tsx
"use client";
```

without a reason.

Optimize:

- images
- fonts
- JavaScript
- animations
- third-party scripts
- network requests

Use `next/image` where appropriate.

Avoid unnecessary dependencies.

---

# 31. Dependency Rules

Before installing a new package:

1. Check whether the project already has it.
2. Check whether Next.js/React provides the functionality.
3. Check whether CSS can solve the problem.
4. Check whether shadcn/Radix provides the component.
5. Check whether an existing project utility can solve it.
6. Only then install a new dependency.

Do not create dependency bloat.

---

# 32. Component Architecture

Prefer:

```text
components/
├── ui/
├── layout/
├── navigation/
└── features/
```

Do not create a component merely because a `<div>` exists.

Create abstractions when they provide:

- reuse
- semantic meaning
- complexity isolation
- testability
- maintainability

---

# 33. Marketing Page Checklist

Before considering a landing page complete:

- [ ] Clear value proposition
- [ ] Clear primary CTA
- [ ] Strong typography
- [ ] Logical information hierarchy
- [ ] Responsive hero
- [ ] Social proof where appropriate
- [ ] Product demonstration
- [ ] Features
- [ ] Benefits
- [ ] Pricing if relevant
- [ ] FAQ if relevant
- [ ] Final CTA
- [ ] Footer
- [ ] SEO metadata
- [ ] Mobile layout
- [ ] Loading performance
- [ ] Accessibility

Do not add every section automatically.

---

# 34. Dashboard Checklist

Before considering a dashboard complete:

- [ ] Clear page title
- [ ] Context
- [ ] Primary action
- [ ] Navigation
- [ ] Useful metrics
- [ ] Main workflow
- [ ] Empty state
- [ ] Loading state
- [ ] Error state
- [ ] Responsive layout
- [ ] Accessible controls
- [ ] Useful data visualization
- [ ] Appropriate table behavior

Do not automatically put four statistic cards at the top.

---

# 35. Final Visual Quality Gate

Before declaring the task complete, perform a visual review.

Ask:

## Hierarchy

- Is the most important information obvious?
- Is the primary action obvious?
- Can a user understand the page quickly?

## Typography

- Are font sizes intentional?
- Are line heights appropriate?
- Are headings and body text clearly differentiated?

## Layout

- Is alignment consistent?
- Is spacing consistent?
- Does the grid make sense?

## Components

- Are buttons consistent?
- Are forms consistent?
- Are icons consistent?
- Are cards actually necessary?

## Color

- Is the palette intentional?
- Is contrast sufficient?
- Are colors semantic?

## Responsive

- Does it work at 375px?
- Does it work at 768px?
- Does it work at desktop?
- Does content overflow?

## Animation

- Does animation serve a purpose?
- Is it too slow?
- Is it distracting?
- Does reduced motion work?

## Performance

- Are images optimized?
- Is unnecessary JavaScript being shipped?
- Are animations performant?

---

# 36. Golden Rule

Before adding something, ask:

> Does this improve usability, hierarchy, branding, storytelling, or feedback?

If the answer is no, do not add it.

The objective is not:

> "Make the website look fancy."

The objective is:

> "Make the website feel intentionally designed."

---

# 37. Preferred Reference Map

Use this map when deciding where to look.

```text
GENERAL WEB DESIGN
→ Awwwards
→ Godly
→ SiteInspire

LANDING PAGES
→ Land-book
→ Lapa Ninja
→ One Page Love

REAL PRODUCT UX
→ Mobbin
→ Page Flows
→ UX Archive

UI COMPONENTS
→ shadcn/ui
→ Radix
→ Origin UI

ADVANCED UI
→ Aceternity UI
→ Magic UI

ANIMATION
→ Motion
→ GSAP
→ ScrollTrigger
→ Lenis

3D
→ Three.js
→ React Three Fiber
→ Drei
→ Spline

ICONS
→ Lucide
→ Phosphor
→ Tabler

TYPOGRAPHY
→ Google Fonts
→ Fontsource

ILLUSTRATIONS
→ unDraw
→ Storyset
→ Blush

BACKGROUNDS
→ Haikei
→ BGJar

CHARTS
→ Recharts
→ Tremor
→ Nivo
→ ECharts

FORMS
→ React Hook Form
→ Zod

ACCESSIBILITY
→ WCAG
→ WAI-ARIA
→ axe

PERFORMANCE
→ Lighthouse
→ PageSpeed Insights
→ WebPageTest
```

---

# 38. Required Behavior for AI Coding Agents

When browser/web access and screenshot capabilities are available:

```text
1. Understand the requested interface.
        ↓
2. Search for relevant design references.
        ↓
3. Open relevant reference websites.
        ↓
4. Capture screenshots of useful references.
        ↓
5. Analyze layout, typography, spacing,
   components, interactions and responsive behavior.
        ↓
6. Create an original design direction.
        ↓
7. Implement using the project's design system.
        ↓
8. Run the application.
        ↓
9. Capture screenshots of the implementation.
        ↓
10. Compare implementation against the
    intended design direction.
        ↓
11. Fix visual inconsistencies.
        ↓
12. Test responsive states.
        ↓
13. Test accessibility.
        ↓
14. Test performance.
        ↓
15. Only then consider the UI complete.
```

If screenshot/browser tooling is unavailable, use the available web resources and local application inspection tools instead. Do not claim to have taken screenshots when the environment does not provide that capability.

---

# 39. Do Not Hallucinate References

Never claim that:

- a website contains a particular component
- a library supports a particular feature
- an API exists
- a reference has a specific design

unless verified.

When external web access is available, verify important implementation details from the official documentation.

For libraries, prefer official documentation over blog posts.

For design inspiration, use the actual referenced website when possible.

---

# 40. Source Priority

For technical implementation:

```text
Official documentation
        ↓
Official GitHub repository
        ↓
Official examples
        ↓
Established community resources
        ↓
General articles
```

For design:

```text
Actual production product
        ↓
Mobbin / Page Flows
        ↓
Curated design galleries
        ↓
Dribbble / Behance
```

---

# 41. Core Principle

A high-quality website is not created by adding more components.

It is created by making better decisions about:

- hierarchy
- typography
- spacing
- interaction
- content
- responsiveness
- accessibility
- performance
- animation
- visual identity

**Use references.**

**Take screenshots when possible.**

**Study the references.**

**Build something original.**

**Then visually inspect the result before declaring it finished.**

<!-- BEGIN:nextjs-agent-rules -->

# This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->
