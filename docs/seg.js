  // Seven-segment digits drawn as vector shapes (no font), so there are no
  // font rendering artefacts, and fixed-width digits so nothing moves.
  // segText(el, "00:13:24") renders into el; size follows el's font-size
  // (1em = digit height) and colour follows el's CSS color.
  (function(){
    var H = 100, W = 54, T = 11, G = 1.6, GAP = 12, COLON = 12, R = 6;
    var MINUS = 48; // width of the minus sign
    var MAP = { '-':'g', '0':'abcdef', '1':'bc', '2':'abged', '3':'abgcd', '4':'fgbc', '5':'afgcd',
                '6':'afgedc', '7':'abc', '8':'abcdefg', '9':'abcdfg' };
    function hseg(xa, xb, y){ var h = T/2;
      return [xa,y, xa+h,y-h, xb-h,y-h, xb,y, xb-h,y+h, xa+h,y+h]; }
    function vseg(x, ya, yb){ var h = T/2;
      return [x,ya, x+h,ya+h, x+h,yb-h, x,yb, x-h,yb-h, x-h,ya+h]; }
    // Every digit gets the same width, so a running countdown never shifts
    // sideways. A "1" sits in the middle of its cell, which keeps the gap
    // around it small and even on both sides.
    function cellWidth(ch){ return ch === ':' ? COLON : ch === '-' ? MINUS : MAP[ch] ? W : 0; }
    function width(text){
      var w = 0, n = 0;
      for (var i = 0; i < text.length; i++) { var cw = cellWidth(text.charAt(i)); if (cw) { w += cw; n++; } }
      return w + Math.max(0, n - 1) * GAP;
    }
    function svg(text){
      var parts = [], x = 0, first = true;
      for (var i = 0; i < text.length; i++) {
        var ch = text.charAt(i), cw = cellWidth(ch);
        if (!cw) continue;
        if (!first) x += GAP;
        first = false;
        if (ch === ':') {
          parts.push('<circle cx="'+(x+COLON/2)+'" cy="31" r="'+R+'"/><circle cx="'+(x+COLON/2)+'" cy="69" r="'+R+'"/>');
        } else {
          var L = x + T/2, Rx = (ch === '1') ? x + W/2 : x + cw - T/2, Tp = T/2, M = H/2, B = H - T/2;
          var segs = { a: hseg(L+G, Rx-G, Tp), b: vseg(Rx, Tp+G, M-G), c: vseg(Rx, M+G, B-G),
                       d: hseg(L+G, Rx-G, B), e: vseg(L, M+G, B-G), f: vseg(L, Tp+G, M-G), g: hseg(L+G, Rx-G, M) };
          var on = MAP[ch];
          for (var k = 0; k < on.length; k++) {
            var p = segs[on.charAt(k)];
            parts.push('<polygon points="' + p.map(function(v){ return Math.round(v*100)/100; }).join(',') + '"/>');
          }
        }
        x += cw;
      }
      var w = Math.max(x, 1);
      return '<svg viewBox="0 0 '+w+' '+H+'" style="height:1em;width:'+(w/H)+'em;display:block;overflow:visible" fill="currentColor" aria-hidden="true">' + parts.join('') + '</svg>';
    }
    window.segWidthEm = function(text){ return width(text) / H; };
    window.segText = function(el, text){
      if (el._seg === text) return;
      el._seg = text;
      el.innerHTML = svg(text);
      el.setAttribute('aria-label', text);
    };
  })();
