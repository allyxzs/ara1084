#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import os, math
from PIL import Image, ImageDraw, ImageFont
ROOT=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..")
ACCENT="#8b7bff"; TITLE="ARA 1084 · Building Lab"; SUB="Sliders project energy & comfort"; HERO="sliders"; CARDS=[('EST. ENERGY', '65 kWh/m²'), ('COMFORT', '82%'), ('SAVING', '38.7%')]
def font(s,b=False):
    p="/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if b else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p,s) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
def frame(t=0.0):
    W,H=1200,750; img=Image.new("RGB",(W,H),(10,9,14)); d=ImageDraw.Draw(img,"RGBA")
    for y in range(H):
        d.line([(0,y),(W,y)],fill=(10+int(8*y/H),9+int(6*y/H),14+int(12*y/H)))
    d.ellipse([-180,-240,460,320],fill=hx(ACCENT)+(52,)); d.ellipse([820,430,1380,920],fill=hx(ACCENT)+(38,))
    d.rounded_rectangle([48,36,620,92],28,fill=(255,255,255,18),outline=(255,255,255,45))
    d.text((72,50),TITLE,font=font(26,True),fill=(248,246,240))
    for i,lab in enumerate(["EN","PT","ES"]):
        x=930+i*72; d.rounded_rectangle([x,36,x+60,92],28,fill=hx(ACCENT) if i==0 else (255,255,255,20))
        d.text((x+16,52),lab,font=font(20,True),fill=(16,12,6) if i==0 else (230,228,220))
    d.text((52,118),SUB,font=font(30,True),fill=(250,248,242))
    d.rounded_rectangle([48,180,700,690],32,fill=(255,255,255,16),outline=(255,255,255,50),width=2)
    if HERO=="matrix":
        labs=[("FIRE",(239,68,68),8.2),("ELECTRICAL",(249,115,22),6.4),("STRUCTURAL",(250,204,21),4.1),("HYDRAULIC",(56,189,248),5.7)]
        for i,(lab,col,v) in enumerate(labs):
            x=84+(i%2)*300; y=222+(i//2)*218
            d.rounded_rectangle([x,y,x+272,y+182],24,fill=(255,255,255,18),outline=col+(230,),width=3)
            d.ellipse([x+24,y+24,x+72,y+72],fill=col); d.text((x+88,y+34),lab,font=font(21,True),fill=(255,255,255))
            d.text((x+24,y+82),f"{v:.1f}",font=font(46,True),fill=(255,255,255))
            d.rounded_rectangle([x+24,y+142,x+248,y+162],10,fill=(255,255,255,35))
            d.rounded_rectangle([x+24,y+142,x+24+224*v/10*(0.85+0.15*t),y+162],10,fill=col)
    elif HERO=="sliders":
        rows=[("INSULATION",0.72),("SHADING",0.45+0.3*t),("OCCUPANCY",0.62)]
        for i,(lab,v) in enumerate(rows):
            y=250+i*128; d.text((92,y-44),lab,font=font(22,True),fill=(240,238,255))
            d.rounded_rectangle([92,y,656,y+20],10,fill=(255,255,255,35))
            d.rounded_rectangle([92,y,92+564*v,y+20],10,fill=hx(ACCENT))
            cx=92+564*v; d.ellipse([cx-24,y-14,cx+24,y+34],fill=(255,255,255),outline=hx(ACCENT),width=6)
        d.text((92,612),f"EST. ENERGY  {118-38*t:.0f} kWh/m²·yr",font=font(34,True),fill=hx(ACCENT))
    elif HERO=="street":
        d.rectangle([70,560,680,640],fill=(30,30,38,255))
        for x in range(90,670,70): d.rectangle([x,594,x+38,602],fill=(255,210,63,180))
        for i in range(6):
            x=110+i*102; on=i not in (2,5) or t>0.7
            d.line([(x,560),(x,330)],fill=(200,200,210),width=8); d.line([(x,330),(x+42,330)],fill=(200,200,210),width=8)
            if on:
                d.ellipse([x+18,306,x+72,360],fill=hx(ACCENT)+(90,)); d.ellipse([x+34,322,x+56,344],fill=hx(ACCENT))
                d.polygon([(x+45,344),(x+2,560),(x+92,560)],fill=hx(ACCENT)+(42,))
            else:
                d.ellipse([x+34,322,x+56,344],fill=(90,90,100))
        d.text((92,232),"UPTIME  83%",font=font(40,True),fill=hx(ACCENT))
    else:
        opts=[("ARTERIAL","150 W · 38 m"),("COLLECTOR","100 W · 32 m"),("LOCAL","60 W · 26 m"),("PEDESTRIAN","35 W · 18 m")]
        for i,(lab,val) in enumerate(opts):
            x=84+(i%2)*300; y=222+(i//2)*218; sel=(i==int(t*3.99))
            d.rounded_rectangle([x,y,x+272,y+182],24,fill=hx(ACCENT)+(70,) if sel else (255,255,255,18),outline=hx(ACCENT)+(255,) if sel else (255,255,255,60),width=4 if sel else 2)
            d.ellipse([x+24,y+26,x+66,y+68],fill=hx(ACCENT)); d.text((x+82,y+34),lab,font=font(21,True),fill=(255,255,255))
            d.text((x+24,y+96),val,font=font(30,True),fill=(255,255,255))
            d.text((x+24,y+140),"LED · spacing",font=font(20),fill=(230,224,210))
    for i,(lab,val) in enumerate(CARDS):
        y=180+i*132; d.rounded_rectangle([732,y,1152,y+112],28,fill=(255,255,255,18),outline=(255,255,255,45))
        d.text((762,y+18),lab,font=font(19,True),fill=hx(ACCENT)); d.text((762,y+48),val,font=font(38,True),fill=(255,255,255))
    d.rounded_rectangle([732,576,1152,690],28,fill=(255,255,255,14),outline=(255,255,255,40))
    d.text((762,600),"127.0.0.1 · offline · EN/PT/ES",font=font(22,True),fill=(235,232,224))
    return img
def main():
    os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
    frame(0.35).save(os.path.join(ROOT,"assets","print.png"))
    frames=[frame(i/11) for i in range(12)]
    frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=140,loop=0)
    print("assets ok")
if __name__=="__main__": main()
