/**
 * Runs before first paint: applies a saved theme and keyset, and marks signed-in visitors, so neither the
 * colours nor the header flicker on a page that was cached without knowing who is looking.
 * Kept as a string because it is both inlined in <head> and matched exactly by the CSP.
 */
export const THEME_SCRIPT =
  "(function(d,t){try{t=localStorage.getItem('theme')}catch(e){}" +
  "if(t==='light'||t==='dark')d.dataset.theme=t;" +
  "try{t=localStorage.getItem('keyset');if(t)d.dataset.keyset=t}catch(e){}" +
  "d.dataset.viewer=/(?:^|; )gh_viewer=[^;]/.test(document.cookie)?'in':'out'" +
  '})(document.documentElement)';
