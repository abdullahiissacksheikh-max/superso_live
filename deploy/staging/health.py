"""Local API probe. Never follow redirects or send credentials."""
import http.client
import sys

def ready():
    for path in ('/health','/ready'):
        conn=http.client.HTTPConnection('127.0.0.1',18080,timeout=3)
        try:
            conn.request('GET',path)
            if conn.getresponse().status!=200:
                return False
        except (OSError,http.client.HTTPException):
            return False
        finally:
            conn.close()
    return True

if __name__=='__main__':
    sys.exit(0 if ready() else 1)
