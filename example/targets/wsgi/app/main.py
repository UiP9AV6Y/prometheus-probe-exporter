#!/usr/bin/env python3

import logging
import sys
from datetime import datetime

from flup.server.fcgi import WSGIServer
from pycnic.core import WSGI, Handler

class health(Handler):
    def get(self):
        now = datetime.now()
        if now.minute % 2 == 0:
            status = "OK"
            code = 200
        else:
            status = "FAIL"
            code = 500

        self.response.status_code = code

        return {"status": status}


class app(WSGI):
    headers = [("Access-Control-Allow-Origin", "*")]
    routes = [("/health", health())]
    logger = logging.getLogger('wsgi.app')


def main():
    logging.basicConfig(level=logging.DEBUG, stream=sys.stderr)
    logger = logging.getLogger(__name__)

    try:
        logger.info("listening on 0.0.0.0:9000")
        WSGIServer(app, bindAddress=("0.0.0.0", 9000), debug=True).run()
    except (KeyboardInterrupt, SystemExit, SystemError):
        logger.info("server shutdown initiated")
    except Exception as e:
        logger.error("server error: %s", repr(e))

    sys.exit(0)


if __name__ == "__main__":
    main()
