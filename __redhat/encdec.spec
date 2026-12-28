%define debug_package   %{nil}
%define _build_id_links none
%define _name   encdec
%define _prefix /opt
%define _version 2.1.0
%define _rel 1
%define _arch x86_64
%define _binaryname encdec

Name:       encdec
Version:    %{_version}
Release:    %{_rel}
Summary:    Encode/decode a file, string or directory

Group:      SSL
License:    GPL-3.0-or-later
URL:        https://github.com/jeanfrancoisgratton/encdec

Source0:    %{name}-%{_version}.tar.gz
#BuildArchitectures: x86_64
BuildRequires: gcc

%description
Encode and decode AES-256 strings and files

%prep
%autosetup

%build
cd src
go mod download
PATH=$PATH:/opt/go/bin go vet ./...
PATH=$PATH:/opt/go/bin go test ./...
MODPATH=$(PATH=$PATH:/opt/go/bin go list -m)
BUILDDATE=$(date -u +%Y-%m-%d)
PATH=$PATH:/opt/go/bin CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid= -X ${MODPATH}/cmd.buildVersion=%{_version} -X ${MODPATH}/cmd.buildDate=${BUILDDATE}" -o %{_builddir}/%{name}-%{version}/%{_binaryname} .

%clean
rm -rf $RPM_BUILD_ROOT

%pre


%install
rm -rf %{buildroot}
install -Dpm 0755 %{_builddir}/%{name}-%{version}/%{_binaryname} %{buildroot}%{_bindir}/%{_binaryname}

%post

%preun

%postun

%files
%defattr(0755,root,root,-)
%{_bindir}/%{_binaryname}



%changelog
* Tue Dec 22 2026 Binary package builder <builder@famillegratton.net> 2.0.0-1
- BREAKING: AES-256 encryption/decryption is no longer supported as we migrated to helperFunctions/v6; the -g now silently no-ops
- chore: update changelog for 1.8.0-1

* Tue Dec 22 2026 Binary package builder <builder@famillegratton.net> 1.8.0-1
- feature: added stdin input capability to string encryption/decryption
- chore: update changelog for 1.7.0-1

* Sun Nov 08 2026 Binary package builder <builder@famillegratton.net> 1.7.0-1
- doc: update
- feature new -g flag so we can encrypt using the aes-256-gcm scheme now
- chore: prepping the manifest for the new way of bump versions

* Tue Oct 13 2026 Binary package builder <builder@famillegratton.net> 1.6.1-1
- bug: added missing dep
- chore (BUILDERS): changed nexus target repository names
- Merge branch 'develop'
- chore: dontexec
- chore: doc update
- Merge remote-tracking branch 'refs/remotes/origin/main'
- bug(ARCHLINUX): fixed Makefile to correctly clean builddir up

* Thu Sep 03 2026 Binary package builder <builder@famillegratton.net> 1.6.0-1
- feat: added a directory encode/decode functionality; go version bump; builddeps update; added windows support
- doc update

* Wed Aug 12 2026 Binary package builder <builder@famillegratton.net> 1.5.0-1
- wrong specfile name in updateChangelog.sh
- removed unneeded files from DEBBUILDER, fixed Makefile in RPMBUILDER
- encode/decode ops handled to the helperFunctions package; fixed major bug where the outfile clobbered the infile
- updated builddeps
- Packaging now runs under Makefiles

* Mon Jul 13 2026 Binary package builder <builder@famillegratton.net> 1.4.1-0
- Added test files, updated doc, moved secret key management from -p to -s

* Sun Jul 12 2026 Binary package builder <builder@famillegratton.net> 1.4.0-0
- SemVer alignment, rpmbuild enhancements, gover update
- removed tito, leftover from previous build system
- updated CL
- Overhauled binary packaging structure, go version bump -> 1.26.3
- updated changelog

* Tue May 12 2026 Binary package builder <builder@famillegratton.net> 1.32.00-0
- Overhauled binary packaging structure, go version bump -> 1.26.3
- updated changelog

* Tue Apr 14 2026 Binary package builder <builder@famillegratton.net> 1.31.00-0
- EncodeString was actually re-encoding the string instead of decoding it
  (jean-francois@famillegratton.net)
- final version output fix (jean-francois@famillegratton.net)
- fixed version output with git commit hash (jean-francois@famillegratton.net)
- fixed version output (jean-francois@famillegratton.net)

* Tue Apr 14 2026 Binary package builder <builder@famillegratton.net> 1.30.00-0
- new package built with tito

* Mon Nov 17 2025 Binary package builder <builder@famillegratton.net> 1.30.00-1
- update rev num as the builddeps got updated (jean-
  francois@famillegratton.net)
- updated builddeps (jean-francois@famillegratton.net)

* Mon Nov 17 2025 Binary package builder <builder@famillegratton.net> 1.30.00-0
- Completed proper error handling (jean-francois@famillegratton.net)
- Fixed package name in abuild script (builder@famillegratton.net)
- apk fix (jean-francois@famillegratton.net)
- interim commit (jean-francois@famillegratton.net)
- Version bump (jean-francois@famillegratton.net)
- removed github actions file, un-needed (jean-francois@famillegratton.net)

* Tue Sep 09 2025 Binary package builder <builder@famillegratton.net> 1.21.03-0
- new package built with tito

* Thu Dec 19 2024 APK Builder <builder@famillegratton.net> 1.21.03-0
- GO version bump (jean-francois@famillegratton.net)

* Sat Oct 19 2024 RPM Builder <builder@famillegratton.net> 1.21.02-0
- re-initialized tito

* Tue Aug 13 2024 RPM Builder <builder@famillegratton.net> 1.21.02-0
- global variable re-scoping (jean-francois@famillegratton.net)

* Mon Aug 12 2024 RPM Builder <builder@famillegratton.net> 1.21.01-0
- version bump, and tag fix in GHA (jean-francois@famillegratton.net)

* Mon Aug 12 2024 RPM Builder <builder@famillegratton.net> 1.21.00-0
- inverted the -q switch (jean-francois@famillegratton.net)

* Mon Aug 12 2024 RPM Builder <builder@famillegratton.net> 1.20.01-2
  francois@famillegratton.net)
- Go and package version bump (jean-francois@famillegratton.net)

* Sun Aug 11 2024 RPM Builder <builder@famillegratton.net> 1.20.01-1
- Make the specfile more arch-independant (jean-francois@famillegratton.net)

* Sun Aug 11 2024 RPM Builder <builder@famillegratton.net> 1.20.01-0
- Changed arch moniker on aarch64 (jean-francois@famillegratton.net)
- Fixed -q issue (jean-francois@famillegratton.net)

* Fri Aug 09 2024 RPM Builder <builder@famillegratton.net> 1.20.00-0
- Better file handling, gha added, go version bump (jean-
  francois@famillegratton.net)

* Tue Jun 25 2024 RPM Builder <builder@famillegratton.net> 1.10.00-0
- Added a -q switch (jean-francois@famillegratton.net)
- Updated to GO 1.22.4 (jean-francois@famillegratton.net)

* Mon Nov 06 2023 RPM Builder <builder@famillegratton.net> 1.02.00-1
- Go version bump (jean-francois@famillegratton.net)

* Mon Nov 06 2023 RPM Builder <builder@famillegratton.net> 1.02.00-0
- Fixed argcount error, version numbering scheme change (jean-
  francois@famillegratton.net)
- Fixed chown issue in packaging (jean-francois@famillegratton.net)

* Wed Aug 02 2023 builder <builder@famillegratton.net> 1.000-1
- Updated changelog and some forgotten relase numbers in packaging scripts
  (jean-francois@famillegratton.net)

* Wed Aug 02 2023 builder <builder@famillegratton.net> 1.000-0
- Prod-ready release: 1.000-0 (jean-francois@famillegratton.net)

* Mon Jul 31 2023 builder <builder@famillegratton.net> 0.200-1
- Doc and version updates (jean-francois@famillegratton.net)

* Mon Jul 31 2023 builder <builder@famillegratton.net> 0.200-0
- Go version bump, also forgotten in previous commits (builder@famillegratton.net)
- Version bump (forgotten in previous commit) (jean-
  francois@famillegratton.net)
- Completed 0.200 (jean-francois@famillegratton.net)
- File Dec-Enc facilities, stub 1 (jean-francois@famillegratton.net)
- New brandh to fully encode/decode files (jean-francois@famillegratton.net)

* Mon Jul 10 2023 builder <builder@famillegratton.net> 0.100-0
- new package built with tito

