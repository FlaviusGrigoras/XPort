---
name: XPort Design System
colors:
  surface: '#131313'
  surface-dim: '#131313'
  surface-bright: '#3a3939'
  surface-container-lowest: '#0e0e0e'
  surface-container-low: '#1c1b1b'
  surface-container: '#201f1f'
  surface-container-high: '#2a2a2a'
  surface-container-highest: '#353534'
  on-surface: '#e5e2e1'
  on-surface-variant: '#b9cacb'
  inverse-surface: '#e5e2e1'
  inverse-on-surface: '#313030'
  outline: '#849495'
  outline-variant: '#3a494b'
  surface-tint: '#00dbe7'
  primary: '#e1fdff'
  on-primary: '#00363a'
  primary-container: '#00f2ff'
  on-primary-container: '#006a71'
  inverse-primary: '#00696f'
  secondary: '#ebb2ff'
  on-secondary: '#520072'
  secondary-container: '#b600f8'
  on-secondary-container: '#fff6fc'
  tertiary: '#e4ffd6'
  on-tertiary: '#053900'
  tertiary-container: '#34fc0d'
  on-tertiary-container: '#106f00'
  error: '#ffb4ab'
  on-error: '#690005'
  error-container: '#93000a'
  on-error-container: '#ffdad6'
  primary-fixed: '#74f5ff'
  primary-fixed-dim: '#00dbe7'
  on-primary-fixed: '#002022'
  on-primary-fixed-variant: '#004f54'
  secondary-fixed: '#f8d8ff'
  secondary-fixed-dim: '#ebb2ff'
  on-secondary-fixed: '#320047'
  on-secondary-fixed-variant: '#74009f'
  tertiary-fixed: '#79ff5b'
  tertiary-fixed-dim: '#2ae500'
  on-tertiary-fixed: '#022100'
  on-tertiary-fixed-variant: '#095300'
  background: '#131313'
  on-background: '#e5e2e1'
  surface-variant: '#353534'
typography:
  display-lg:
    fontFamily: Inter
    fontSize: 48px
    fontWeight: '700'
    lineHeight: 56px
    letterSpacing: -0.02em
  headline-md:
    fontFamily: Inter
    fontSize: 24px
    fontWeight: '600'
    lineHeight: 32px
    letterSpacing: -0.01em
  body-md:
    fontFamily: Inter
    fontSize: 16px
    fontWeight: '400'
    lineHeight: 24px
    letterSpacing: 0em
  mono-data:
    fontFamily: JetBrains Mono
    fontSize: 14px
    fontWeight: '400'
    lineHeight: 20px
    letterSpacing: 0em
  mono-label:
    fontFamily: JetBrains Mono
    fontSize: 12px
    fontWeight: '600'
    lineHeight: 16px
    letterSpacing: 0.05em
rounded:
  sm: 0.125rem
  DEFAULT: 0.25rem
  md: 0.375rem
  lg: 0.5rem
  xl: 0.75rem
  full: 9999px
spacing:
  unit: 4px
  gutter: 1.5rem
  margin-sm: 1rem
  margin-md: 2rem
  margin-lg: 4rem
  max-width: 1440px
---

## Brand & Style
This design system targets high-end network engineers and security professionals who require precision tools that look as powerful as they perform. The brand personality is "The Silent Guardian"—sophisticated, impenetrable, and lightning-fast.

The aesthetic blends **Glassmorphism** with a **Cyber-Security** edge. It utilizes deep, ink-like blacks to establish an infinite canvas, punctuated by ultra-thin glowing borders and vibrant neon accents that represent data flow and system status. Visuals should evoke a sense of looking through a high-tech terminal interface, where every element feels engineered for low-latency performance.

## Colors
The palette is rooted in a "Deep Dark" foundation to minimize eye strain during long-haul monitoring sessions. 

- **Primary (Electric Cyan):** Used for active states, data streams, and primary actions. It represents connectivity.
- **Secondary (Neon Purple):** Reserved for encryption, tunneling, and premium security features.
- **Tertiary (Safety Green):** Exclusively for "System Healthy" indicators, successful port-forwarding, and active TCP/UDP status.
- **Neutrals:** Midnight Black (#0A0A0A) serves as the base layer, while Charcoal Gray (#1A1A1A) provides depth for elevated surfaces and containers.

## Typography
The system uses a dual-font approach. **Inter** provides high readability for navigation and general UI interaction, ensuring the tool feels modern and accessible. **JetBrains Mono** (replacing Roboto Mono for superior legibility) is used for all technical data, IP addresses, port numbers, and log outputs to emphasize the engineering-first nature of the product.

Large display headers should use tight letter-spacing to feel more compact and impactful. Technical labels must always be uppercase to evoke a "NASA control room" feel.

## Layout & Spacing
The layout follows a strict **12-column fixed grid** on desktop, centering the content at a maximum width of 1440px to ensure data density remains manageable. 

A 4px baseline rhythm is enforced for all component heights and internal padding. For the dashboard view, a sidebar-heavy layout is preferred, keeping the primary network stats and "Active Tunnels" list pinned to the left, while the main viewport contains the glassmorphism cards and terminal output.

## Elevation & Depth
Depth is created through **Glassmorphism** rather than traditional drop shadows. 

1.  **Level 0 (Base):** Midnight Black (#0A0A0A).
2.  **Level 1 (Cards):** Charcoal Gray (#1A1A1A) with 60% opacity and a 20px background blur.
3.  **Level 2 (Modals/Dropdowns):** Charcoal Gray with 80% opacity, 40px blur, and a 1px solid border using `border_glass`.

Borders are the primary indicator of depth. Active cards or focused inputs should use a subtle outer glow (0px 0px 8px) in the Primary Cyan color rather than a heavy shadow.

## Shapes
This design system uses a **Soft (0.25rem)** roundedness to maintain a precise, technical look without feeling overly "organic" or "bubbly." 

Large containers like cards use `rounded-lg` (0.5rem), while buttons and technical badges use the base 0.25rem radius. This creates a sharp, military-spec aesthetic that aligns with the cyber-security theme.

## Components

- **Glassmorphism Cards:** Must feature a 1px top-left highlight border to simulate light hitting glass. Content inside should have ample padding (24px).
- **Neon-Outlined Buttons:** Ghost-style buttons with 1px borders using Primary Cyan or Secondary Purple. On hover, the border glows and a 5% color fill is applied to the background.
- **Technical Badges:** Small, rectangular tags for `TCP`, `UDP`, or `TLS 1.3`. Use JetBrains Mono font. Background should be a dark tint of the accent color (e.g., dark green for TCP) with high-contrast text.
- **Log Terminal:** A dedicated section with #000000 background. Text must be JetBrains Mono in primary Cyan (for commands) and White (for output). Lines should highlight on hover.
- **Status Indicators:** Pulsing 8px circles. Safety Green for "Live," Neon Purple for "Encrypted," and Electric Cyan for "Transferring."
- **Inputs:** Darker than the surface level (#050505) with a bottom-only border that glows Cyan when focused.