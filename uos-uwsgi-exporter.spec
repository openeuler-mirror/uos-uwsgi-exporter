%define         debug_package %{nil}
Name:           uos-uwsgi-exporter
Version:        1.0.0
Release:        1%{?dist}
Summary:        A Go-based Prometheus exporter for uWSGI metrics

License:        MIT
URL:            https://gerrit-dev.uniontech.com/admin/repos/uos/uos-uwsgi-exporter
Source0:        %{name}-%{version}.tar.gz

ExclusiveArch:  x86_64 aarch64
BuildRequires:  /usr/lib/rpm/macros.d/macros.systemd
BuildRequires:  golang
Requires:       bash

%description
The uos-uwsgi-exporter is a Go-based Prometheus exporter that collects 
and exports metrics from uWSGI application servers. It supports multiple 
uWSGI instances, various connection types (Unix socket, TCP), and 
provides comprehensive monitoring metrics including worker status, 
request statistics, memory usage, and application-level metrics.

%prep
%autosetup

%build
export GOPROXY=https://goproxy.cn,direct
export GO111MODULE=on

# 构建uWSGI exporter
echo "Building uos-uwsgi-exporter..."
make build

%install
# 创建必要的目录
mkdir -p %{buildroot}%{_bindir}
mkdir -p %{buildroot}%{_unitdir}
mkdir -p %{buildroot}%{_sysconfdir}/uos-uwsgi-exporter

# 安装二进制文件
cp build/bin/uos_uwsgi_exporter %{buildroot}%{_bindir}/uos-uwsgi-exporter

# 安装systemd服务文件
cp uwsgi_exporter.service %{buildroot}%{_unitdir}/uos-uwsgi-exporter.service

# 安装配置文件
cp config/example.yaml %{buildroot}%{_sysconfdir}/uos-uwsgi-exporter/config.yaml

# 安装Grafana仪表板配置
cp config/uwsgi-sample-dashboard.json %{buildroot}%{_sysconfdir}/uos-uwsgi-exporter/

%post
%systemd_post uos-uwsgi-exporter.service

%preun
%systemd_preun uos-uwsgi-exporter.service

%postun
%systemd_postun_with_restart uos-uwsgi-exporter.service

%files
%{_bindir}/uos-uwsgi-exporter
%{_unitdir}/uos-uwsgi-exporter.service
%{_sysconfdir}/uos-uwsgi-exporter/config.yaml
%{_sysconfdir}/uos-uwsgi-exporter/uwsgi-sample-dashboard.json

%doc README.md
%doc docs/CONFIG_GUIDE.md
%doc docs/UWSGI_CONFIG.md
%doc PROJECT_SUMMARY.md

%changelog
* Wed Sep 25 2025 Your Name <your.email@uniontech.com> - 1.0.0-1
- Initial package for uos-uwsgi-exporter
- Support for uWSGI metrics collection
- Prometheus integration
- Multiple socket types support (Unix, TCP)
- Comprehensive monitoring metrics
- Grafana dashboard included
- systemd service integration
