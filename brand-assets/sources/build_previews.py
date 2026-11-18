from PIL import Image,ImageDraw,ImageFont,ImageOps
from pathlib import Path
R=Path(__file__).resolve().parents[1]
DARK='#101322'; PANEL='#1A1F32'; INK='#EFF0F8'; MUTED='#ABB1CC'; LIGHT='#F4F3F9'; BLACK='#1B2033'; VIOLET='#AAA7FF'
FONT='/System/Library/Fonts/Avenir Next.ttc'
def font(size,bold=False): return ImageFont.truetype(FONT,size,index=2 if bold else 7)
def text(im,xy,s,size=22,color=INK,bold=False): ImageDraw.Draw(im).text(xy,s,font=font(size,bold),fill=color)
def rect(im,box,fill,r=20): ImageDraw.Draw(im).rounded_rectangle(box,radius=r,fill=fill)
def paste(im,path,box,fit=False):
 a=Image.open(R/path).convert('RGBA');w=box[2]-box[0];h=box[3]-box[1]
 if fit: a=ImageOps.fit(a,(w,h),method=Image.Resampling.LANCZOS)
 else: a.thumbnail((w,h),Image.Resampling.LANCZOS)
 x=box[0]+(w-a.width)//2;y=box[1]+(h-a.height)//2;im.paste(a,(x,y),a)
def circle(im,path,xy,size):
 a=ImageOps.fit(Image.open(R/path).convert('RGB'),(size,size),method=Image.Resampling.LANCZOS);mask=Image.new('L',(size,size));ImageDraw.Draw(mask).ellipse((0,0,size-1,size-1),fill=255);im.paste(a,xy,mask)
def base(title,subtitle,height=1100):
 im=Image.new('RGB',(1600,height),DARK);text(im,(64,38),'SUPERSO LIVE  /  VISUAL IDENTITY',16,VIOLET,True);text(im,(64,72),title,45,INK,True);text(im,(64,138),subtitle,19,MUTED);return im
im=base('One system. A connected foundation.','Review board 01  ·  Original vector identity, quiet architecture and theme-safe applications')
rect(im,(64,198,788,490),PANEL);rect(im,(812,198,1536,490),LIGHT)
text(im,(92,220),'DARK / MAIN LOCKUP',15,MUTED,True);text(im,(840,220),'LIGHT / ALTERNATE LOCKUP',15,'#646A7C',True)
paste(im,'logos/superso-main-logo.png',(98,280,752,442));paste(im,'logos/superso-alternate-logo.png',(846,280,1500,442))
paste(im,'backgrounds/superso-premium-background.webp',(64,518,1000,1045),fit=True)
# Placement representation, not a screenshot of a live application.
rect(im,(330,638,738,933),'#171C2D',16);text(im,(366,672),'Developer workspace',25,INK,True);text(im,(366,716),'Sign in to continue',18,MUTED)
rect(im,(366,766,704,806),'#252B42',8);rect(im,(366,823,704,867),VIOLET,8);text(im,(494,831),'Sign in',18,BLACK,True)
text(im,(88,1005),'BACKGROUND / CONTENT-SAFE CENTER',15,INK,True)
rect(im,(1024,518,1536,1045),PANEL);text(im,(1052,546),'SYMBOL / SMALL-SIZE CHECK',15,MUTED,True)
paste(im,'logos/superso-brand-mark.png',(1165,595,1397,827))
for x,size in [(1070,16),(1160,24),(1256,32),(1370,48)]:
 paste(im,'logos/superso-brand-mark.png',(x,873,x+size,873+size));text(im,(x-5,939),f'{size}px',15,MUTED)
text(im,(1052,995),'Use symbol in existing square logo slots.',16,MUTED)
im.save(R/'previews/brand-overview.png',optimize=True)

im=base('Infrastructure, made tangible.','Review board 02  ·  Conceptual product illustrations, not application screenshots',1250)
for i,(name,label,caption) in enumerate([
 ('authentication','Authentication','Protected identity and controlled access.'),('database','Database','Organized collections and connected data.'),
 ('notifications','Notifications','One event, multiple delivery channels.'),('realtime','Realtime','Coordinated updates across connected nodes.')]):
 x=64+(i%2)*748;y=200+(i//2)*504
 rect(im,(x,y,x+724,y+490),PANEL)
 paste(im,f'product-features/{name}.webp',(x+12,y+12,x+712,y+406),fit=True)
 text(im,(x+28,y+420),label,25,INK,True);text(im,(x+28,y+459),caption,17,MUTED)
im.save(R/'previews/product-gallery.png',optimize=True)

im=base('Founder portrait / identity review','Review board 03  ·  Same supplied subject; AI-refined and source-photo options shown separately')
rect(im,(64,200,796,1040),PANEL);rect(im,(820,200,1536,1040),LIGHT)
text(im,(92,225),'AI-REFINED PORTRAIT',18,MUTED,True)
paste(im,'founder/founder-profile-photo.webp',(100,276,760,936))
text(im,(104,971),'Lighting and framing refined. Owner likeness approval required.',17,MUTED)
text(im,(852,225),'AVATAR / DARK + LIGHT CONTEXT',18,'#62687A',True)
rect(im,(852,276,1194,585),DARK,16);circle(im,'founder/owner-avatar.webp',(901,310),240)
circle(im,'founder/owner-avatar.webp',(1236,310),240)
text(im,(870,620),'SOURCE-PHOTO OPTION / NO SYNTHESIZED FACE',16,'#62687A',True)
paste(im,'founder/founder-source-photo-option.webp',(872,669,1180,977))
text(im,(1218,690),'Original pixels',23,BLACK,True)
text(im,(1218,736),'Crop + downsample',18,'#62687A')
text(im,(1218,768),'only. Included for',18,'#62687A')
text(im,(1218,800),'strict fidelity.',18,'#62687A')
for x,sz in [(1230,32),(1310,48),(1418,64)]:
 circle(im,'founder/owner-avatar.webp',(x,880),sz);text(im,(x,966),f'{sz}px',15,'#62687A')
im.save(R/'previews/founder-preview.png',optimize=True)
print('Created all three review boards.')
