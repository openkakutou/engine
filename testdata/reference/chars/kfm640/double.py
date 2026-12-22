"""Writes chars/kfm640: Kung Fu Man written in a 640 by 480 localcoord, every length of
kfm.cns, kfm.cmd and kfm.air doubled (decision 045). Usage: python3 -I double.py chars/kfm chars/kfm640"""
import re,sys,collections
src, dst = sys.argv[1], sys.argv[2]   # kfm dir, output dir
import os, shutil
os.makedirs(dst, exist_ok=True)
for f in os.listdir(src):
    if f not in ('kfm.cns','kfm.air','kfm.def'):
        shutil.copy(os.path.join(src,f), dst)
num = r'-?(?:\d+\.?\d*|\.\d+)'
def dbl(v):
    x = float(v)*2
    return ('%g' % x)
def dbl_list(text):
    # double every plain number of a comma list; leave expressions alone unless pure numbers
    parts = text.split(',')
    out=[]
    for p in parts:
        s=p.strip()
        if re.fullmatch(num, s): out.append(' '+dbl(s))
        else: out.append(p)
    return ','.join(out).lstrip() if parts else text
LEN_PARAMS = {'ground.velocity','air.velocity','guard.velocity','airguard.velocity','down.velocity','sparkxy','guard.dist',
 'ground.cornerpush.veloff','mindist','maxdist','yaccel','accel','ampl','fall.envshake.ampl','envshake.ampl','snap','fall.xvelocity','fall.yvelocity'}
XY_TYPES = {'velset','veladd','posadd','posset'}
TRIG = re.compile(r'((?:vel|pos)\s*[xy]|p2bodydist\s*x|p2dist\s*x|(?:back|front)edge(?:body)?dist)\s*(<=|>=|!=|<|>|=)\s*('+num+')', re.I)
changed=collections.Counter(); stdef=False
def cns(text):
    global stdef
    out=[]; ctype=None
    for line in text.split('\n'):
        raw=line; body,sep,cm=line.partition(';')
        m=re.match(r'\s*\[(State|Statedef)\b', body, re.I)
        if m: ctype=None; stdef=bool(re.match(r'\s*\[Statedef',body,re.I))
        m=re.match(r'\s*type\s*=\s*(\w+)', body, re.I)
        if m: ctype=m.group(1).lower()
        m=re.match(r'(\s*)([A-Za-z0-9_.]+)(\s*=\s*)(.*?)(\s*)$', body)
        if m:
            ind,key,eq,val,tail=m.groups(); k=key.lower()
            if re.match(r'trigger', k):
                nv=TRIG.sub(lambda t:t.group(1)+' '+t.group(2)+' '+dbl(t.group(3)), val)
                if nv!=val: changed['trigger']+=1; val=nv
            elif k=='velset' and stdef:
                val=dbl_list(val); changed['statedef velset']+=1
            elif ctype is not None and (k in LEN_PARAMS or (k in ('x','y') and ctype in XY_TYPES) or (k=='pos' and ctype in ('bindtotarget','targetbind','helper','explod','projectile','posset')) or (k=='value' and ctype=='width')):
                nv=dbl_list(val)
                if nv==val and not re.fullmatch(r'[-+0-9., ]*',val): print('NOT DOUBLED',ctype,key,val)
                else: changed[(ctype,k)]+=1
                val=nv
            body=ind+key+eq+val+tail
        out.append(body+sep+cm)
    return '\n'.join(out)
t=open(os.path.join(src,'kfm.cns'),encoding='latin-1').read()
SIZE=['ground.back','ground.front','air.back','air.front','height','attack.dist','proj.attack.dist','head.pos','mid.pos','shadowoffset','draw.offset']
VEL=['walk.fwd','walk.back','run.fwd','run.back','jump.neu','jump.back','jump.fwd','runjump.back','runjump.fwd','airjump.neu','airjump.back','airjump.fwd','air.gethit.groundrecover','air.gethit.airrecover.add','air.gethit.airrecover.back','air.gethit.airrecover.fwd','air.gethit.airrecover.up','air.gethit.airrecover.down','air.gethit.ko.add','air.gethit.ko.ymin','ground.gethit.ko.add','ground.gethit.ko.ymin']
MOV=['airjump.height','yaccel','stand.friction.threshold','crouch.friction.threshold','air.gethit.groundlevel','air.gethit.groundrecover.ground.threshold','air.gethit.groundrecover.groundlevel','air.gethit.airrecover.threshold','air.gethit.airrecover.yaccel','air.gethit.trip.groundlevel','down.bounce.offset','down.bounce.yaccel','down.bounce.groundlevel','down.friction.threshold','down.gethit.offset']
sec=None; lines=[]
for line in t.split('\n'):
    body,sep,cm=line.partition(';')
    m=re.match(r'\s*\[(\w+)\]',body)
    if m: sec=m.group(1).lower()
    m=re.match(r'(\s*)([A-Za-z0-9_.]+)(\s*=\s*)(.*?)(\s*)$',body)
    if m and ((sec=='size' and m.group(2).lower() in SIZE) or (sec=='velocity' and m.group(2).lower() in VEL) or (sec=='movement' and m.group(2).lower() in MOV)):
        ind,key,eq,val,tail=m.groups(); body=ind+key+eq+dbl_list(val)+tail; changed[sec]+=1
    lines.append(body+sep+cm)
t=cns('\n'.join(lines))
open(os.path.join(dst,'kfm.cns'),'w',encoding='latin-1').write(t)
a=open(os.path.join(src,'kfm.air'),encoding='latin-1').read()
def clsn(m):
    return m.group(1)+', '.join(dbl(x) for x in m.group(2).split(','))
a2=re.sub(r'(?im)^(\s*Clsn[12]\[\d+\]\s*=\s*)([-\d, ]+)', lambda m: m.group(1)+','.join(dbl(x.strip()) for x in m.group(2).split(',')), a)
open(os.path.join(dst,'kfm.air'),'w',encoding='latin-1').write(a2)
d=open(os.path.join(src,'kfm.def'),encoding='latin-1').read().replace('localcoord = 320,240','localcoord = 640,480')
open(os.path.join(dst,'kfm.def'),'w',encoding='latin-1').write(d)
cmdsrc=open(os.path.join(src,'kfm.cmd'),encoding='latin-1').read().split('\n')
outc=[]
for l in cmdsrc:
    body,sep,cm=l.partition(';')
    if re.match(r'\s*trigger',body,re.I):
        body=TRIG.sub(lambda m:m.group(1)+' '+m.group(2)+' '+dbl(m.group(3)),body)
    outc.append(body+sep+cm)
open(os.path.join(dst,'kfm.cmd'),'w',encoding='latin-1').write('\n'.join(outc))
c=open(os.path.join(dst,'kfm.cns'),encoding='latin-1').read()
# the two lengths written inside an expression
c=c.replace('x = 15 - BackEdgeBodyDist','x = 30 - BackEdgeBodyDist').replace('pos = 0, floor (screenpos y) - 50','pos = 0, floor (screenpos y) - 100')
open(os.path.join(dst,'kfm.cns'),'w',encoding='latin-1').write(c)
print(dict(changed))
