ARG VERSION
ARG CODENAME
ARG DEV_REGISTRY

FROM ${DEV_REGISTRY}/drycc/go-dev:latest AS build
ADD . /workspace
RUN export GO111MODULE=on \
  && cd /workspace \
  && sed -i "s#canary#$VERSION#g" version/version.go \
  && CGO_ENABLED=0 init-stack go build -o /usr/local/bin/drycc drycc.go

FROM ${DEV_REGISTRY}/drycc/base:${CODENAME}

ENV DRYCC_UID=1001 \
  DRYCC_GID=1001 \
  DRYCC_HOME_DIR=/workspace

COPY --from=build /usr/local/bin/drycc /usr/local/bin/drycc

ADD docker/rootfs /

RUN install-packages bash-completion git vim-tiny \
  && groupadd drycc --gid ${DRYCC_GID} \
  && useradd drycc -u ${DRYCC_UID} -g ${DRYCC_GID} -s /bin/bash -m -d ${DRYCC_HOME_DIR} \
  && mkdir -p /etc/wait \
  && chown ${DRYCC_GID}:${DRYCC_UID} /etc/wait /usr/local/bin \
  && echo 'alias cd="echo \"cd: restricted\"; false"' > ${DRYCC_HOME_DIR}/.bash_aliases \
  && echo 'alias unalias="echo \"unalias: restricted\"; false"' >> ${DRYCC_HOME_DIR}/.bash_aliases \
  && for cmd in ls git date vi cat sed clear find flock bash mkdir sleep dircolors; do \
       ln -f "$(readlink -f "/usr/bin/$cmd")" "/usr/local/bin/$cmd"; \
     done \
  && apt autoremove python3 -yq \
  && rm -rf /var/lib/apt/lists/* /sbin /usr/sbin /usr/bin

ENTRYPOINT [ "/entrypoint.sh" ]

ENV PATH=/usr/local/bin
ENV DRYCC_PROFILE=/tmp/drycc.json

USER ${DRYCC_UID}
WORKDIR ${DRYCC_HOME_DIR}
