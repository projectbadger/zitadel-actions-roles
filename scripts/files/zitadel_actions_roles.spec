%define debug_package %{nil}

# Replaced on build
%define version _VERSION_
%define patch _PATCH_

Name:    zitadel-actions-roles
Version: %{version}
Release: %{patch}%{?dist}
BuildArch: x86_64
Summary: Zitadel Actions microservice
License: GPL3
URL:     https://github.com/projectbadger/zitadel-actions-roles

Requires(pre): shadow-utils

%define src_service %{_sourcedir}/scripts/files/%{name}.service
%define src_config %{_sourcedir}/scripts/files/config.example.yml
%define src_bin %{_sourcedir}/%{name}-linux-amd64

%define logdir %{_localstatedir}/log
%define gs_logdir %{logdir}/%{name}
%define gs_confdir %{_sysconfdir}/%{name}
%define serviceuser zitadel
%define servicegroup zitadel

%description
Zitadel Actions - Roles is a Zitadel actions v2 microservice server that remaps claims for custom functionality


%pre
# Create user
getent group %{servicegroup} >/dev/null || groupadd -r %{servicegroup}
getent passwd %{serviceuser} >/dev/null || \
    useradd -r -g %{serviceuser} -d %{gs_confdir} -s /sbin/nologin \
    -c "Zitadel service account" %{serviceuser}


%build
# Create service file
sed -i 's*__CONFIG_FILE__*%{gs_confdir}/config.yml*' %{src_service}
sed -i 's*__BIN_FILE__*%{_bindir}/%{name}*' %{src_service}
sed -i 's*__DESCRIPTION__*%{summary}*' %{src_service}
sed -i 's*__SERVICE_USER__*%{serviceuser}*' %{src_service}
sed -i 's*__SERVICE_GROUP__*%{servicegroup}*' %{src_service}
cat %{src_service}

# Create a default config
sed -i 's*__LOG_FILE__*%{gs_logdir}/%{name}.log*' %{src_config}
# Set file mode
chmod 644 %{src_service}
chmod 644 %{src_config}

%install
rm -rf %{buildroot}

# Installing
# Create log dir
mkdir -p %{buildroot}/%{_bindir} %{buildroot}/%{gs_confdir} %{buildroot}/%{gs_logdir}

# Install the latest config
install -D -m 640 %{src_config} %{buildroot}/%{gs_confdir}/config.yml

# Install the latest service file
install -D -m 644 %{src_service} %{buildroot}/%{_unitdir}/%{name}.service
# Install the binary
install -m 750 %{src_bin} %{buildroot}/%{_bindir}/%{name}

%post
chown -R %{serviceuser} %{gs_logdir}
chown root:%{serviceuser} %{gs_confdir}/config.yml
chown -R root:%{serviceuser} %{_bindir}/%{name}
test -d /run/systemd/system && /usr/bin/systemctl daemon-reload
test -d /run/systemd/system && /usr/bin/systemctl enable %{name}.service
test -d /run/systemd/system && /usr/bin/systemctl start %{name}.service

%postun
# Stop service
test -d /run/systemd/system && /usr/bin/systemctl stop %{name}.service
test -d /run/systemd/system && /usr/bin/systemctl disable %{name}.service

$clean
rm -rf %{buildroot}

%files
%defattr(-,root,root,-)
%attr(750, root, %{servicegroup}) %{_bindir}/%{name}
%config(noreplace) %{gs_confdir}/config.yml
%config(noreplace) %{_unitdir}/%{name}.service
%attr(750, %{serviceuser}, root) %{gs_logdir}

