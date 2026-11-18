from pathlib import Path
from fontTools.ttLib import TTFont
from fontTools.pens.svgPathPen import SVGPathPen
from html import escape
ROOT=Path(__file__).resolve().parents[1]
# Original continuous modular S: 45-degree terminals and a protected central channel.
SYMBOL='M72 24H224L192 56H88L64 80V104H176L224 152V200L200 224H32L64 192H176L192 176V168L160 136H64L32 104V64Z'
font=TTFont('/System/Library/Fonts/Avenir Next.ttc',fontNumber=2)
glyphs=font.getGlyphSet(); cmap=font.getBestCmap(); units=font['head'].unitsPerEm
label='Superso Live'; tracking=-10
advance=sum(glyphs[cmap[ord(c)]].width+tracking for c in label)
scale=810/advance
paths=[];x=0
for c in label:
 glyph=glyphs[cmap[ord(c)]];pen=SVGPathPen(glyphs);glyph.draw(pen)
 if pen.getCommands(): paths.append(f'<path transform="translate({x} 0)" d="{pen.getCommands()}"/>')
 x+=glyph.width+tracking
wordmark='<g id="wordmark" transform="translate(326 201) scale('+str(scale)+' '+str(-scale)+')">'+''.join(paths)+'</g>'
def svg(w,h,body,title):
 return f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}" role="img" aria-label="{escape(title)}"><title>{escape(title)}</title>{body}</svg>'
for variant,ink,violet in [('main','#F1F2F8','#AAA7FF'),('alternate','#171B2C','#5551C9')]:
 symbol=f'<g id="superso-symbol" transform="translate(32 32)"><path fill="{violet}" d="{SYMBOL}"/></g>'
 body=symbol+f'<g fill="{ink}">{wordmark}</g>'
 (ROOT/'logos'/f'superso-{variant}-logo.svg').write_text(svg(1200,320,body,'Superso Live'))
 # Secondary source retains editable text; production vector has outlined text for portability.
 live=symbol+f'<text x="326" y="201" fill="{ink}" font-family="Avenir Next, sans-serif" font-weight="600" font-size="134" letter-spacing="-1.3">Superso Live</text>'
 (ROOT/'sources'/f'superso-{variant}-live-text.svg').write_text(svg(1200,320,live,'Superso Live editable text master'))
for name,color in [('superso-brand-mark','#AAA7FF'),('superso-symbol-light','#5551C9'),('superso-symbol-monochrome','#FFFFFF')]:
 body=f'<g id="superso-symbol" transform="scale(2)"><path fill="{color}" d="{SYMBOL}"/></g>'
 (ROOT/'logos'/f'{name}.svg').write_text(svg(512,512,body,'Superso Live symbol'))
print('Created outlined SVG lockups, live-text sources and theme/monochrome symbols.')
