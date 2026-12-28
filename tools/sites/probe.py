# Checks the ready lists (lists/sites.json) from a plain connection in Iran, around Masir: is a name
# filtered, and does the site refuse Iran? "open" is no proof: a provider can route some names abroad.
# Usage: python3 probe.py names.txt result.jsonl
import socket,struct,ssl,sys,json,random,re
from concurrent.futures import ThreadPoolExecutor
IF=socket.if_nametoindex('en0')
def bound(kind):
    s=socket.socket(socket.AF_INET,kind); s.setsockopt(socket.IPPROTO_IP,25,struct.pack('I',IF)); return s
def dns(name,server='8.8.8.8'):
    q=struct.pack('>HHHHHH',random.randrange(65536),256,1,0,0,0)+b''.join(bytes([len(p)])+p.encode() for p in name.split('.'))+b'\0\0\1\0\1'
    for _ in range(3):
        s=bound(socket.SOCK_DGRAM); s.settimeout(3)
        try:
            s.sendto(q,(server,53)); d=s.recv(2048)
        except OSError: continue
        finally: s.close()
        n=struct.unpack('>H',d[6:8])[0]; i=len(q); out=[]
        for _ in range(n):
            while d[i]&0xc0!=0xc0 and d[i]: i+=d[i]+1
            i+=2 if d[i]&0xc0 else 1
            t,_,_,l=struct.unpack('>HHIH',d[i:i+10]); i+=10
            if t==1: out.append(socket.inet_ntoa(d[i:i+4]))
            i+=l
        return out
    return None
ctx=ssl.create_default_context(); ctx.check_hostname=False; ctx.verify_mode=ssl.CERT_NONE
UA='Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15'
def web(name,ip):
    s=bound(socket.SOCK_STREAM); s.settimeout(7)
    try:
        s.connect((ip,443)); step='tls'; t=ctx.wrap_socket(s,server_hostname=name)
        t.sendall(f'GET / HTTP/1.1\r\nHost: {name}\r\nUser-Agent: {UA}\r\nAccept: text/html,*/*\r\nAccept-Language: en\r\nConnection: close\r\n\r\n'.encode())
        b=b''
        while len(b)<30000:
            c=t.recv(8192)
            if not c: break
            b+=c
        h,_,body=b.partition(b'\r\n\r\n'); h=h.decode('latin1')
        code=int(h.split()[1]); loc=re.search(r'(?im)^location: *(\S+)',h)
        text=re.sub(r'<(script|style).*?</\1>|<[^>]+>',' ',body.decode('utf8','ignore'),flags=re.S)
        hint=re.search(r'(?i).{0,60}(your (country|region|location)|sanction|embargo|not available in|unsupported (country|region)|export control|restricted (country|region)).{0,60}',text)
        return dict(code=code,loc=loc and loc[1][:120],hint=hint and ' '.join(hint[0].split()),cf='cf-mitigated' in h.lower())
    except Exception as e: return dict(err=type(e).__name__+' '+str(e)[:60])
    finally: s.close()
def one(d):
    r={'d':d}
    for n in (d,'www.'+d):
        a=dns(n)
        if a: break
    r['ip']=a and a[:2]; r['n']=n
    if a is None: r['s']='dns?'
    elif not a: r['s']='noname'
    elif a[0].startswith('10.10.34.'): r['s']='FILTERED'
    else:
        w=web(n,a[0]); 
        if w.get('loc') and re.match(r'https://(www\.)?'+re.escape(d)+r'/?$',w['loc']) and n!='www.'+d:
            a2=dns('www.'+d)
            if a2: w=web('www.'+d,a2[0]) if 'www.' in w['loc'] else w
        r.update(w); c=w.get('code')
        r['s']='refused' if c in(403,451) and not w['cf'] else 'hint' if w.get('hint') else 'challenge' if w.get('cf') else 'error' if 'err' in w else 'open'
    return r
if __name__=='__main__':
    names=[x.strip() for x in open(sys.argv[1]) if x.strip()]
    with ThreadPoolExecutor(60) as p, open(sys.argv[2],'w') as f:
        for r in p.map(one,names): f.write(json.dumps(r,ensure_ascii=False)+'\n')
