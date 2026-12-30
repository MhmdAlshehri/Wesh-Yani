import subprocess
from PIL import Image
AR="Noto Kufi Arabic,Noto Sans Arabic"; LA="DejaVu Sans,Noto Sans"
bg='''<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#1B212E"/><stop offset="1" stop-color="#1C9A7A"/></linearGradient></defs><rect x="4" y="4" width="248" height="248" rx="56" fill="url(#g)"/>'''
big=f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256">{bg}
<path d="M88 24H168a20 20 0 0 1 20 20V96a20 20 0 0 1-20 20H142L128 132L114 116H88a20 20 0 0 1-20-20V44a20 20 0 0 1 20-20Z" fill="#fff"/>
<text x="128" y="99" font-family="{LA}" font-weight="700" font-size="80" text-anchor="middle" fill="#1C9A7A">A</text>
<rect x="62" y="142" width="132" height="90" rx="10" fill="#A8D9F7"/>
<text id="ain" x="108" y="AINY" font-family="{AR}" font-weight="700" font-size="82" text-anchor="middle" fill="#1B212E">ع</text>
<path d="M150 158v74l17-15 12 27 18-8-12-27h24Z" fill="#fff" stroke="#1B212E" stroke-width="9" stroke-linejoin="round" paint-order="stroke"/></svg>'''
small=f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256">{bg.replace('x="4" y="4" width="248" height="248" rx="56"','width="256" height="256" rx="48"')}
<rect x="44" y="16" width="168" height="112" rx="22" fill="#fff"/>
<text x="128" y="112" font-family="{LA}" font-weight="700" font-size="112" text-anchor="middle" fill="#12745B">A</text>
<rect x="44" y="140" width="168" height="104" rx="12" fill="#A8D9F7"/>
<text x="128" y="SAINY" font-family="{AR}" font-weight="700" font-size="104" text-anchor="middle" fill="#1B212E">ع</text></svg>'''
open('big.svg','w').write(big.replace('AINY','194'));open('small.svg','w').write(small.replace('SAINY','202'))
def r(n,s): subprocess.run(['rsvg-convert','-w',str(s),'-h',str(s),n+'.svg','-o',f'{n}{s}.png'],check=True); return Image.open(f'{n}{s}.png').convert('RGBA')
ims={s:r('small' if s<=24 else 'big',s) for s in (16,20,24,32,40,48,64,256)}
ims[256].save('icon.ico',append_images=[ims[s] for s in ims if s!=256],sizes=[(s,s) for s in ims])
r('big',1024)
W=Image.new('RGBA',(760,300),(240,240,240,255));W.alpha_composite(ims[256],(10,20));x=290
for s in (64,48,32,24,20,16): W.alpha_composite(ims[s],(x,20));x+=s+10
x=290
for s in (24,16): 
    z=ims[s].resize((s*6,s*6),0);W.alpha_composite(z,(x,120));x+=s*6+20
W.save('sheet.png')
