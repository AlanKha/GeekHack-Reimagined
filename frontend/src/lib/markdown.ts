import 'server-only';
import MarkdownIt from 'markdown-it';
import sanitizeHtml from 'sanitize-html';

/*
 * Two independent layers. markdown-it runs with raw HTML turned off and only accepts the link
 * schemes below; sanitize-html then checks the output against an allowlist, so a bug or a new
 * default in the parser cannot turn a post into a script.
 */

const LINK_SCHEMES = ['http', 'https', 'mailto'];
const EXTERNAL_REL = 'nofollow ugc noopener';

const md = new MarkdownIt({ html: false, linkify: true, breaks: true, typographer: false });

md.validateLink = (url) => {
  const value = url.trim().toLowerCase();
  if (/^[/#]/.test(value)) return !/^\/[/\\]/.test(value);
  return LINK_SCHEMES.some((scheme) => value.startsWith(`${scheme}:`));
};

// A post must not be able to make readers' browsers call a server of the author's choosing.
md.renderer.rules.image = (tokens, index) => {
  const token = tokens[index];
  const src = String(token?.attrGet('src') ?? '');
  const alt = token?.content.trim();
  const label = md.utils.escapeHtml(alt ? `Image: ${alt}` : 'Image');
  return `<a class="image-link" href="${md.utils.escapeHtml(src)}">${label}</a>`;
};

// `[![alt](image)](page)` would nest links, so inside a link an image is only its description.
md.core.ruler.push('images_in_links', (state) => {
  for (const block of state.tokens) {
    let depth = 0;
    for (const token of block.children ?? []) {
      if (token.type === 'link_open') depth += 1;
      else if (token.type === 'link_close') depth -= 1;
      else if (token.type === 'image' && depth > 0) {
        token.type = 'text';
        token.content = token.content || 'image';
        token.children = null;
      }
    }
  }
});

// Posts sit under an <h2>, so their headings start at <h3> and never skip a level.
md.core.ruler.push('heading_levels', (state) => {
  const open: number[] = [];
  let level = 3;
  for (const token of state.tokens) {
    if (token.type === 'heading_open') {
      const depth = Number(token.tag.slice(1));
      while (open.length > 0 && (open.at(-1) ?? 0) >= depth) open.pop();
      open.push(depth);
      level = Math.min(2 + open.length, 6);
    }
    if (token.type === 'heading_open' || token.type === 'heading_close') token.tag = `h${level}`;
  }
});

// Wide tables scroll inside their own box, which therefore has to be reachable by keyboard.
md.renderer.rules.table_open = () => '<div class="scroll" tabindex="0"><table>';
md.renderer.rules.table_close = () => '</table></div>';
const code = (content: string) =>
  `<pre tabindex="0"><code>${md.utils.escapeHtml(content)}</code></pre>`;
md.renderer.rules.fence = (tokens, index) => code(tokens[index]?.content ?? '');
md.renderer.rules.code_block = (tokens, index) => code(tokens[index]?.content ?? '');

const options: sanitizeHtml.IOptions = {
  allowedTags: [
    ...['p', 'br', 'hr', 'strong', 'em', 's', 'a', 'blockquote', 'ul', 'ol', 'li', 'pre', 'code'],
    ...['h3', 'h4', 'h5', 'h6', 'div', 'table', 'thead', 'tbody', 'tr', 'th', 'td'],
  ],
  allowedAttributes: {
    a: ['href', 'rel', 'class'],
    ol: ['start'],
    pre: ['tabindex'],
    div: ['class', 'tabindex'],
  },
  allowedClasses: { a: ['image-link'], div: ['scroll'] },
  allowedSchemes: LINK_SCHEMES,
  allowProtocolRelative: false,
  transformTags: {
    a: (tagName, attribs) => ({
      tagName,
      attribs: /^[/#]/.test(attribs.href ?? '') ? attribs : { ...attribs, rel: EXTERNAL_REL },
    }),
  },
};

export function renderMarkdown(source: string): string {
  return sanitizeHtml(md.render(source), options);
}
