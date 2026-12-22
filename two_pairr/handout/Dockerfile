FROM python:3.15.3-slim-trixie

RUN apt-get update && \
    apt-get -y upgrade && \
    apt-get install -y --no-install-recommends socat && \
    rm -rf /var/lib/apt/lists/*

RUN groupadd -r ctf && useradd --no-log-init -r -g ctf -d /home/ctf ctf

WORKDIR /home/ctf

COPY requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt

COPY --from=poker_core . ./poker_core
COPY ./chall ./chall
COPY entrypoint.sh ./entrypoint.sh

RUN chown -R root:ctf /home/ctf && \
    chmod -R 750 /home/ctf && \
    chmod +x /home/ctf/entrypoint.sh

USER ctf

EXPOSE 1001 1002

CMD ["/home/ctf/entrypoint.sh"]