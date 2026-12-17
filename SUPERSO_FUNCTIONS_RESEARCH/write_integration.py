"""Compatibility entry point; retired templates never rewrite reviewed manual chapters.
Default read-only --check. Explicit --write renders only research_tools.TARGETS.
"""
import sys
sys.dont_write_bytecode = True
from research_tools import main
if __name__ == '__main__':
    raise SystemExit(main())
