import stylelint from 'stylelint';

const RULE_NAME = 'birthseed/no-magic-values';

const messages = stylelint.utils.ruleMessages(RULE_NAME, {
  rawColor: (prop, val) => `Magic color "${val}" in "${prop}". Use a semantic token variable (var(--...)) from design/tailwind.theme.css.`,
  magicLength: (prop, val) => `Magic length "${val}" in "${prop}". Use a design token (var(--spacing-*), var(--text-*), var(--radius-*), var(--size-*), or theme(--...)).`,
  magicDuration: (prop, val) => `Magic duration "${val}" in "${prop}". Use a motion token (var(--duration-fast), var(--duration-base), var(--duration-slow), etc.).`,
  magicZIndex: (val) => `Magic z-index "${val}". Use a layer token (var(--z-base), var(--z-raised), var(--z-sticky), var(--z-dropdown), var(--z-popover), var(--z-drawer), var(--z-modal), var(--z-tutorial), var(--z-toast), var(--z-modal-toast)).`,
  rawDataUri: (prop) => `Inline data URI in "${prop}". Move asset data URIs into a token in design/tailwind.theme.css.`,
});

const ALLOWED_LENGTHS = new Set(['0', '0px', '1px', '100vh', '100vw']);
const DURATION_PROPS = new Set([
  'transition',
  'transition-duration',
  'transition-delay',
  'animation',
  'animation-duration',
  'animation-delay',
]);

const RAW_COLOR_RE = /(?:#[0-9a-fA-F]{3,8}\b|\b(?:rgba?|hsla?|oklch|oklab|lab|lch|hwb)\s*\()/g;
const LENGTH_RE = /(?<![a-zA-Z0-9_-])(-?(?:\d+\.?\d*|\.\d+)(?:px|rem|em|ch|vh|vw|dvh|svh|lvh|vmin|vmax|ex|cm|mm|in|pt|pc))\b/gi;
const DURATION_RE = /(?<![a-zA-Z0-9_-])(\d*\.?\d+(?:ms|s))\b/gi;

function isInsideTokenDefinitionBlock(node) {
  let cur = node.parent;
  while (cur) {
    if (cur.type === 'atrule' && (cur.name === 'theme' || cur.name === 'property')) {
      return true;
    }
    if (cur.type === 'rule') {
      const sel = cur.selector || '';
      if (/(?:^|,)\s*(?::root|:host|\[data-theme\s*=)/.test(sel)) {
        return true;
      }
    }
    cur = cur.parent;
  }
  return false;
}

function stripVarAndThemeCalls(value) {
  // Replace var(--...) and theme(--...) identifiers so token names like --spacing-1px never false-match.
  return value
    .replace(/\bvar\(\s*--[a-zA-Z0-9_-]+/g, 'var(')
    .replace(/\btheme\(\s*--[a-zA-Z0-9_-]+/g, 'theme(');
}

const noMagicValuesPlugin = stylelint.createPlugin(RULE_NAME, (primaryOption) => {
  return (root, result) => {
    const validOptions = stylelint.utils.validateOptions(result, RULE_NAME, {
      actual: primaryOption,
      possible: [true, false],
    });
    if (!validOptions || !primaryOption) return;

    root.walkDecls((decl) => {
      const prop = decl.prop.toLowerCase();
      const rawVal = decl.value.trim();

      // Custom property declarations inside @theme / :root / [data-theme=...] define the token layer itself.
      if (prop.startsWith('--') && isInsideTokenDefinitionBlock(decl)) {
        return;
      }

      if (/data:image\//i.test(rawVal)) {
        stylelint.utils.report({
          result,
          ruleName: RULE_NAME,
          message: messages.rawDataUri(decl.prop),
          node: decl,
        });
        return;
      }

      const cleaned = stripVarAndThemeCalls(rawVal);

      // 1. Raw colors
      for (const m of cleaned.matchAll(RAW_COLOR_RE)) {
        stylelint.utils.report({
          result,
          ruleName: RULE_NAME,
          message: messages.rawColor(decl.prop, m[0]),
          node: decl,
        });
      }

      // 2. Magic lengths
      for (const m of cleaned.matchAll(LENGTH_RE)) {
        const tok = m[1].toLowerCase();
        if (ALLOWED_LENGTHS.has(tok)) continue;
        stylelint.utils.report({
          result,
          ruleName: RULE_NAME,
          message: messages.magicLength(decl.prop, m[1]),
          node: decl,
        });
      }

      // 3. Magic durations
      if (DURATION_PROPS.has(prop)) {
        for (const m of cleaned.matchAll(DURATION_RE)) {
          const tok = m[1].toLowerCase();
          if (tok === '0s' || tok === '0ms') continue;
          stylelint.utils.report({
            result,
            ruleName: RULE_NAME,
            message: messages.magicDuration(decl.prop, m[1]),
            node: decl,
          });
        }
      }

      // 4. Magic z-index integers
      if (prop === 'z-index' && /^-?\d+$/.test(cleaned)) {
        stylelint.utils.report({
          result,
          ruleName: RULE_NAME,
          message: messages.magicZIndex(cleaned),
          node: decl,
        });
      }
    });
  };
});

noMagicValuesPlugin.ruleName = RULE_NAME;
noMagicValuesPlugin.messages = messages;

export default {
  plugins: [noMagicValuesPlugin],
  rules: {
    'birthseed/no-magic-values': true,
    'color-no-hex': true,
    'color-named': 'never',
    'function-disallowed-list': ['rgb', 'rgba', 'hsl', 'hsla', 'hwb', 'lab', 'lch', 'oklab', 'oklch'],
    'declaration-property-value-disallowed-list': {
      'z-index': ['/^-?\\d+$/'],
      'transition-duration': ['/^\\d*\\.?\\d+(?:ms|s)$/i'],
      'animation-duration': ['/^\\d*\\.?\\d+(?:ms|s)$/i'],
    },
  },
  overrides: [
    {
      files: ['**/tailwind.theme.css'],
      rules: {
        'color-no-hex': null,
        'function-disallowed-list': null,
      },
    },
  ],
};
