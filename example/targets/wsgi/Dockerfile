FROM docker.io/library/python:3.14.0-slim

RUN set -xe ; \
    groupadd --gid 10000 app \
    && useradd --uid 10000 --gid app \
      --shell /bin/bash --no-create-home \
      --home /usr/src/app app

WORKDIR /usr/src/app
COPY requirements.txt ./
RUN set -xe; \
    pip3 install --no-cache-dir \
      -r requirements.txt
ENTRYPOINT ["/usr/src/app/main.py"]

COPY ./app/ ./

USER app
