import { describe, expect, it } from 'vitest';
import { renderMarkdown } from './markdown';

describe('renderMarkdown', () => {
  it.each([
    '<script>alert(1)</script>',
    '<img src=x onerror=alert(1)>',
    '<svg/onload=alert(1)>',
    '<a href="javascript:alert(1)">x</a>',
    '[x](javascript:alert(1))',
    '[x](JaVaScRiPt:alert(1))',
    '[x](java&#x09;script:alert(1))',
    '[x](javascript&colon;alert(1))',
    '[x](data:text/html;base64,PHNjcmlwdD4=)',
    '[x](vbscript:msgbox(1))',
    '[x](//evil.example)',
    '[x](/\\evil.example)',
    '![x](javascript:alert(1))',
    '![x" onerror="alert(1)](https://a.example/x.png)',
    '[x](https://a.example "t\\" onmouseover=\\"alert(1)")',
    '<https://a.example/"onclick="alert(1)>',
    '```\n</code></pre><script>alert(1)</script>\n```',
    '```"><script>alert(1)</script>\ncode\n```',
    '<!--<img src="--><img src=x onerror=alert(1)//">',
    '| a |\n|---|\n| <iframe src=//evil.example> |',
    '<style>*{display:none}</style>',
    '<base href="https://evil.example/">',
  ])('renders %j without anything active', (source) => {
    // Remove every tag that is exactly what the renderer may write. No tag may be left over.
    const html = renderMarkdown(source);
    const rest = html
      .replace(
        /<a (?:class="image-link" )?href="(?:https?:\/\/|mailto:|\/(?![/\\])|#)[^"<>]*"(?: class="image-link")?(?: rel="nofollow ugc noopener")?>/g,
        '',
      )
      .replace(/<(?:pre|div class="scroll") tabindex="0">/g, '')
      .replace(/<ol start="\d+">/g, '')
      .replace(
        /<\/?(?:p|a|pre|code|div|table|thead|tbody|tr|th|td|em|strong|ul|ol|li|blockquote)>|<[bh]r \/>/g,
        '',
      );
    expect(rest).not.toMatch(/[<>]/);
  });

  it('marks links to other sites as user content and leaves our own alone', () => {
    expect(renderMarkdown('https://example.com')).toContain('rel="nofollow ugc noopener"');
    expect(renderMarkdown('[#3](/t/1#post-3)')).toBe('<p><a href="/t/1#post-3">#3</a></p>\n');
  });

  it('never loads images, not even inside a link', () => {
    const html = renderMarkdown(
      '![desk](https://t.example/p.png) [![a](https://t.example/q.png)](https://b.example)',
    );
    expect(html).not.toContain('<img');
    expect(html).toContain('>Image: desk</a>');
    expect(html.match(/<a /g)).toHaveLength(2);
  });

  it('starts headings at h3 and never skips a level', () => {
    const html = renderMarkdown('## A\n\n#### B\n\n## C');
    expect(html.match(/<h\d>/g)).toEqual(['<h3>', '<h4>', '<h3>']);
  });
});
