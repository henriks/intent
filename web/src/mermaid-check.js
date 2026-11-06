import { parse, PeleError } from 'pele';

// A data-only interface for the embedded runtime. Parsing does not render SVG
// or execute diagram content as JavaScript.
globalThis.intentMermaidCheck = source => {
  try {
    const model = parse(source);
    return JSON.stringify({ checked: true, valid: true, diagram_type: model.mermaidType });
  } catch (error) {
    const known = error instanceof PeleError;
    const code = known ? error.code : 'engine';
    return JSON.stringify({
      checked: known && ['syntax', 'semantic'].includes(code), valid: false, code,
      message: String(error.message || error).slice(0, 4096),
      diagram_type: known ? error.mermaidType : null,
      line: known ? error.line : 0, column: known ? error.column : 0,
    });
  }
};
