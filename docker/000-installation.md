# Docker Desktop and Engine Installation

## Ubuntu

### 1. Need rquirement other terminall install

```bash
sudo apt install gnome-terminal
```

### 2. 공식 도커 서명키 발급 및 서명 [Add Offical docker gpg key]

```bash
sudo apt update
sudo apt install ca-certificates curl
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc
```

### 3. 공식 도커 리포지토리와 리소스 추가 다운로드 [Add Offical docker repository resource]

```bash
sudo tee /etc/apt/sources.list.d/docker.sources <<EOF
Types: deb
URIs: https://download.docker.com/linux/ubuntu
Suites: $(. /etc/os-release && echo "${UBUNTU_CODENAME:-$VERSION_CODENAME}")
Components: stable
Architectures: $(dpkg --print-architecture)
Signed-By: /etc/apt/keyrings/docker.asc
EOF
```

#### APT Update

```bash
sudo apt update
```

### 4. 도커 활성화 및 자동 시작

```bash
sudo systemctl status docker
```

```bash
sudo systemctl start docker && sudo systemctl enable docker
```

#### 선택. 일반 사용자 도커 엔진 사용 권한 부여

```bash
sudo chmod 666 /var/run/docker.sock
```

> [!WARNING]
> 해당 권한을 부여할 시 반드시 이용에 적합한 사용자인지 확인을 해야하고, 이는 시스템에 악영향을 끼칠 수 있다. 대신 대부분 도커를 설치 완료되면, 그룹이 생기는데 특정 사용자를 그룹에 추가하면 `sudo`를 추가할 필요 없이 어드민과 동등한 명령어는 사용할 수 있되 일부 시스템 명령어는 제한되는 걸로 기억한다.

#### 선택. Docker desktop 설치

```bash
 sudo apt-get update
 curl -sl https://desktop.docker.com/linux/main/amd64/docker-desktop-amd64.deb?utm_source=docker&utm_medium=webreferral&utm_campaign=docs-driven-download-linux-amd64
 sudo apt install ./docker-desktop-amd64.deb
```

> [!WARNING]
> [선택. Docker Desktop 설치](#선택-docker-desktop-설치)에서 사용되는 명령어는 amd64 기반 OS 체제에서 보여주는 예시 명령어이기 때문에 반드시 사용자는 사용중인 OS의 체제에 맞게 설치해야 한다.

**Docker 리소스 위치**

```bash
# Input
which docker.sock
```

```bash
# Result
/var/run/docker.sock
```

**사용중인 도커 엔진 또는 데스크탑 목록 확인**

```bash
docker context ls
```
```bash
NAME              DESCRIPTION                               DOCKER ENDPOINT                                    ERROR
default           Current DOCKER_HOST based configuration   unix:///var/run/docker.sock                        
desktop-linux *   Docker Desktop                            unix:///home/geonwoo/.docker/desktop/docker.sock   
```

**도커 엔진 혹은 데스크탑 사용 전환**
```bash
docker context use default<or desktop-linux>
```

> [!IMPORTANT]
> 기존에 사용하던 도커 엔진이나 도커 데스크탑에서 시스템 변경을 하기전에 가동중인 리소스가 있다면 필수로 정리 해야한다. 정리하지 않게되면 포트를 실시간으로 점유하여 새로 컨테이너를 생성 중 포트 할당 불가로 생성이 안된다.
> https://github.com/geonwoo8873/tour-learn-collection/issues/31

### 5. 도커 권한 부여

해당 내용은 보안과 직접적인 연관이 깊기 때문에 최대한 구체적인 내용이 작성이 될 예정이지만, 현재 작성자는 모든 보안의 전문적인 지식이 없을 뿐 더러 직업이 보안 엔지니어가 아니기 때문에 일시적인 방법일 뿐이다. 별도 보안에 대한 내용은 직접 검색하면서 찾아야 하며, 이에 대한 내용은 주의해서 작성될 것이다.

```bash
sudo usermod -aG docker <username>
```
### 6. 다른 PC에서의 도커 사용

현재 작성자는 유휴 리소스 OS가 Ubuntu를 사용하여 작성하는 과정이다. 해당 OS외 별도의 다른 플랫품이라면 공식 문서를 참고하면 된다. 또한 1번 부터 4번 혹은 5번까지 진행이 완료 됐다면 네트워크 요청이 완료되는지도 확인이 필요하다.

```bash
# Input
docker context create <별칭> "host=ssh:/사용자@IP주소"
```

```bash
# Input
docker context ls
```

```bash
# Result
PS C:\Windows\System32> docker context ls
NAME            DESCRIPTION                               DOCKER ENDPOINT                             ERROR
default         Current DOCKER_HOST based configuration   npipe:////./pipe/docker_engine
desktop-linux   Docker Desktop                            npipe:////./pipe/dockerDesktopLinuxEngine
homelab *                                                 ssh://geonwoo@***.***.**.*
```