FROM debian:12-slim

# 使用中科大 apt 源
RUN sed -i 's|deb.debian.org|mirrors.ustc.edu.cn|g' /etc/apt/sources.list.d/debian.sources

RUN apt-get update && apt-get install -y --no-install-recommends \
    openvpn \
    easy-rsa \
    iptables \
    iproute2 \
    procps \
    python3 \
    python3-pip \
    && rm -rf /var/lib/apt/lists/*

# 安装 Python 依赖
RUN pip3 install --no-cache-dir pyotp --break-system-packages

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

VOLUME ["/etc/openvpn"]

ENTRYPOINT ["/entrypoint.sh"]
