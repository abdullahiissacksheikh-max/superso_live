import sys,re
def check(path):
    s=open(path).read(); st=[]; i=0; line=1; n=len(s)
    pairs={')':'(',']':'[','}':'{'}
    while i<n:
        c=s[i]
        if c=='\n': line+=1
        if s.startswith('//',i):
            j=s.find('\n',i); i=n if j<0 else j; continue
        if s.startswith('/*',i):
            j=s.find('*/',i); line+=s[i:j].count('\n'); i=j+2; continue
        m=re.match(r"r?('''|\"\"\"|'|\")",s[i:])
        if m:
            raw=s[i]=='r'; q=m.group(1); i+=len(m.group(0))
            while i<n and not s.startswith(q,i):
                if s[i]=='\n': line+=1
                if s[i]=='\\' and not raw: i+=2; continue
                if s.startswith('${',i) and not raw:
                    d=1; i+=2
                    while d:
                        if s[i]=='{': d+=1
                        elif s[i]=='}': d-=1
                        i+=1
                    continue
                i+=1
            i+=len(q); continue
        if c in '([{': st.append((c,line))
        elif c in ')]}':
            if not st or st[-1][0]!=pairs[c]: return f"{path}:{line}: unexpected {c} (open {st[-1] if st else None})"
            st.pop()
        i+=1
    return f"{path}: unclosed {st[-3:]}" if st else None
bad=[r for r in map(check,sys.argv[1:]) if r]
print("\n".join(bad) or f"balanced: {len(sys.argv)-1} files"); sys.exit(1 if bad else 0)
