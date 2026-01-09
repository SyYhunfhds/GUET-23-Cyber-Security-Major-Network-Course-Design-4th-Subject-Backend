FROM docker.1panel.live/library/ubuntu:22.04

# 设置环境变量，避免安装过程中出现交互式提示
ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && \
    apt-get install -y snmpd snmp snmp-mibs-downloader && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/* && \
    mkdir -p /var/run/snmpd

RUN echo "rocommunity public" > /etc/snmp/snmpd.conf && \
    echo "rwcommunity public" >> /etc/snmp/snmpd.conf && \
    echo "master no" >> /etc/snmp/snmpd.conf

# 修复 MIB 加载
RUN sed -i 's/^mibs :/# mibs :/g' /etc/snmp/snmp.conf || true

# 暴露端口
EXPOSE 160/udp 161/udp

CMD ["/usr/sbin/snmpd", "-f", "-Lo", "-c", "/etc/snmp/snmpd.conf", "udp:0.0.0.0:161"]
