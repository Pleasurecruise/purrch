# ADR-0001: Layers Split From Pose SVGs

## Context

The cat is layered vector art that code moves every frame. Users must be able to make
their own styles in any vector editor, with gradients, masks, clip paths and style
sheets intact.

## Decision

A style keeps one SVG per pose, as an artist draws it. At load time `style` turns each
`<g id="…">` into a layer and the art between groups into small SVGs, each cropped to
what it draws. The view draws every layer with `Painter.Image` inside one
`Painter.Transform` around the layer's `data-pivot`.

Colour slots are CSS custom properties (`var(--fur)`) set on the root element. The heat
and break-stretch overlays are the same pose built in one colour and drawn at an opacity.

## Consequences

- Whatever MyGo's SVG renderer draws works in a style; the contract check rejects the
  rest by name.
- Shapes are never bent: the hanging body moves layer by layer on the segment chain.
- Each style builds a few dozen small SVGs once, in well under a second.
