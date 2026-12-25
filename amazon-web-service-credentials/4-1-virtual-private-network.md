# Virtual Private Network [VPN]

## 1. 가상 프라이빗 게이트웨이 [Virtual Private Gateway]

![alt text](./img/aws-vpn-gateway.png)

가상 프라이빗 게이트웨이는 Site-to-Site VPN 연결의 AWS 측에 있는 VPN Concentrator이다. 게이트웨이를 생성하여 Site-to-Site VPN 연결에 액세스해야 하는 리소스가 포함된 Virtual Private Cloud(`VPC`)에 연결한다.

가상 프라이빗 게이트웨일를 생성할 때 AWS 측 게이트웨의 프라이빗 자율 시스템 번호(`ASN`)을 지정할 수 있으며, 지정하지 않았을 경우 기본 ASN으로 생성된다. 가상 프라이빗 게이트웨이를 만든 후에는 추가로 ASN에 대한 변경을 진행할 수 없기 때문에 ASN에서 확인을 하려면 VPC 콘솔의 가상 프라이빗 게이트웨이 페이지에서 세부 정보를 보거나 AWS CLI 명령을 사용하면 된다. 단 가상 프라이빗 게이트웨이는 IPv6를 지원하지 않아 필요한 경우 VPN 연결에 전송 게이트웨이나 Cloud WAN을 추가로 사용해야 한다.

## 2. Transit Gateway의 핵심 개념

![alt text](./img/aws-vpn-transit-gateway.png)

전송 게이트웨이는 VPC와 온프레미스 네트워크를 상호 연결하는 데 사용할 수 있는 전송 허브로 클라우드 인프라카 세계적으로 확장됨에 따라 리전 간 피어링은 AWS 글로벌 인프라를 사용해 전송 게이트웨이를 함께 연결한다. 이에 따라 AWS 데이터 센터 간의 모든 네트워크 트래픽은 물리 계층(`OSI L1`)에서 자동으로 암호화된다.

전송 게이트웨의 Site-to-Site VPN 연결은 터널 내에서 IPv4또는 IPv6 트래픽을 지원할 수 있고 외부 터널 IP 주소에 대해 IPv6 주소를 지원한다. Transit Gateway의 핵심적인 개념은 `연결`, `Transit Gateway MTU(최대 전송 단위)`, `암호화 제어`, `Transit Gateway 라우팅 테이블`, `라우팅 전파`로 구성되어 있으니 필히 한 번은 꼭 확인하는 것을 권장한다.


#### 연결

- 연결은 다음과 같이 여러 사례에서 연결할 수 있도록 지원한다.
  - 하나 이상의 VPC
  - Connect SD-WAN 혹은 서드 파티 네트워크 어플라이언스
  - AWS Direct Connect Gateway 또는 다른 Transit Gateway에 대한 VPN 연결
  - 전송 게이트웨이에 대한 VPN 집중기 혹은 Client VPN Endpoint
  - 네트워크 함수 연결

#### Transit Gateway MTU [최대 전송 단위]

네트워크 연결의 MTU는 연결을 통해 전달할 수 있도록 허용되는 최대 크기의 패킷 크기 바이트단위이다. 연결의 MTU가 클수록 하나의 패킷으로 전달할 수 있는 데이터의 총량은 늘어나지만 그만큼 안전성에 리스크가 존재하지만 전송 게이트웨이는 VPCs, Direct Connect Transit Gateway Connect 및 피어링 연결 간의 트래픽에 대해 8,500 Byte의 MTU를 지원한다. VPN 연결을 통한 트래픽은 최대 1,500 Byte의 MTU를 가질 수 있다.

> [!NOTE]
> - **MUT: Maximum Transmission Unit**

#### 암호화 제어

전송 게이트웨이에 연결된 VPCs의 모든 트래픽에 대해 Encryption-in-Transit를 적용하는 암호화 제어를 지원하도록 구성할 수 있다. 암호화 제어가 활성화되면 VPCs에 전송 게이트웨이를 연결할 수 있으며, 이 기능은 모든 트래픽이 암호화되도록 하여 네트워크 통신에 향상된 보안을 제공한다.

#### Transit Gateway 라우팅 테이블

기본 라우팅 테이블을 가지며 선택적으로 추가 라우팅 테이블을 가질 수 있다. 패킷의 대상 IP 주소를 기반으로 다음 홉을 결정하는 동적 및 정적 라우팅이 필요하며, 이러한 경로의 대상은 모든 Transit Gateway Attachment일 수 잇기에 기본적으로 기본 Transit Gateway 라우팅 테이블과 연결된다.

#### 라우팅 전파

VPC, VPN 연결 또는 Direct Connect 게이트웨이는 Transit Gateway 라우팅 테이블에 라우팅을 비교적 동적으로 전파할 수 있다. Connect 연결을 사용하면 라우팅이 기본적으로 Transit Gateway 라우팅 테이블에 전파되고, VPC를 사용하는 경우 트래픽을 Transit Gateway로 보내려면 정적 라우팅을 생성해야 한다. 하지만 VPN을 연결을 사용하면 Border Gateway Protocol(`BGP`)을 사용해 Transit Gateway에서온프레미스 라우터로 라우팅이 전파되기에 Direct Connect 게이트웨이를 사용하면 허용된 접두사는 BGP를 사용해 온프레미스 라우터로 생성된다. 피어링 연결을 사욜하는 경우 피어링 연결을 바라보게 하여 라우팅 테이블에서 정적 라우팅을 만들어야 한다.

## 3. VPN 고객 게이트웨이 [VPN Customer Gateway]

![alt text](./img/aws-vpn-customer-gateway.png)

### 3.1 고객 게이트웨이 디바이스

고객 게이트웨이 디바이스는 VPN 연결을 위해 고객 측에 설치된 물리적 디바이스 또는 소프트웨어 애플리케이션이다. VPN 연결로 작업하도록 디바이스를 구성하고 기본적으로 고객 게이트웨이 디바이스는 트래픽을 생성하고 IKE(`Internet Ket Exchange`) 협상 프로세스를 시작하여 VPN 연결을 위한 터널을 표시해야 한다. 대신 AWS가 IKE 협상 프로세스를 시작해야 하는 것으로 지정하도록 연결을 구성할 수 있다.

외부 터널 IP 주소에 IPv6를 사용하는 경우 고객 게이트웨이 디바이스는 IPv6 주소 지정을 지원하고 엔드포인트로 IPsec 터널을 설정할 수 있어야 한다.

### 3.2 고객 게이트웨이

고객 게이트웨이는 온프레미스 네트워크의 고객 게이트웨이 디바이스를 나타내는 AWS 에서 생성하는 리소스이다. 고객 게이트웨이를 생성할 때 디바이스에 대한 정보를 제공한다. Site-to-Site VPN 연결에서 Amazon VPC를 사용하려면 사용자 또는 네트워크 관리자가 원격 네트워크에서 고객 게이트웨이 디바이스 또는 애플리케이션도 함께 구성해야 한다. VPN 연결을 생성하면 사용자에게 필요한 구성 정보가 제공되며 일반적으로 네트워크 관리자가 이에 대한 구성을 수행하여 고객 게이트웨이 요구 사항 및 구성에 대한 부분은 `고객 게이트웨이 디바이스`를 참고하면 된다.

### 3.3 IPv6 고객 게이트웨이

IPv6 외부 터널 IP와 함게 사용할 고객 게이트웨이를 생성할 때 IPv4 주소 대신 지정하여 AWS 관리 콘솔 또는 CLI를 사용하여 생성할 수 있다. 또한 주소는 고객 게이트웨이 디바이스의 인터넷 라우팅이 가능한 유효한 주소여야 한다.

## 4. VPN 라우팅 옵션 [VPN Routing Option]

AWS는 가상 프라이빗 게이트웨이의 라우팅 결정에 영향을 미치기 위해 특정 BGP 경로를 노출할 것을 권장한다. 디바이스 관련 명령에 대해서는 공급업체 설명을 참고하면 된다.

여러 개의 VPN 연결을 생성할 때, 가상 프라이빗 게이트웨이는 고정으로 배정되는 경로 또는 BGP 경로 알림을 사용하여 알맞은 VPN 연결로 네트워크 트래픽을 보낸다. 라우팅은 VPN 연결의 구성 방식에 따라 다르기 때문에 가상 프라이빗 게이트웨이에 동일한 경로가 존재하는 경우에는 BGP에서 알려주는 경로보다 고정으로 배정된 경로가 우선시된다. BGP 광고를 사용하는 옵션을 선택하면 정적 라우팅을 지정할 수 없다.

### 4.1 정적 및 동적 라우팅

고객 게이트웨이 디바이스의 제조업체와 모델에 따라 라우팅 유형을 선택할 수 있으며, 고객 게이트웨이 디바이스에서 Border Gateway Protocol을 지원할 경우 VPN 연결을 구성할 대 동적 라우팅을 지정한다. BGP를 지원하지 않은 경우 디폴트로 정적 라우팅을 지정한다.

BGP 광고를 지원하는 디바이스를 사용하는 경우 디바이스에서 BGP를 사용하여 해당 라우팅을 가상 프라이빗 게이트웨이에 광고하기 때문에 연결에 대한 정적 라우팅을 지정할 필요가 없지만, BGP 광고를 지원하지 않는 디바이스를 사용하는 경우 정적 라우팅을 선택하고, 가상 프라이빗 게이트웨이에 전달할 라우팅을 네트워크에 대해 입력해야 한다. BGP 프로토콜은 첫 번째 터널이 다운될 경우 두 번째 VPN 터널에 대한 장애 조치를 지원할 수 있는 강력한 라이브니스 탐지 검사를 제공하므로 가능하다면 BGP 지원 디바이스를 사용하는 것이 좋다.

BGP를 지원하지 않는 디바이스는 상태 확인을 수행하여 필요할 경우 두 번째 터널로 장애 조치를 지원할 수 있다. 온프레미스 네트워크에서 VPN 연결로 트래픽을 라우팅하도록 고객 게이트웨이 디바이스를 구성해야 한다. 

### 4.2 라우팅 테이블 및 라우팅 우선 순위

라우팅 테이블에 따라 VPC에서 네트워크 트래픽이 전달되는 위치가 결정된다. VPC 라우팅 테이블에서 원격 네트워크에 대한 경로를 추가하고 가상 프라이빗 게이트웨이를 대상으로 지정해야 하기 때문에 사용자의 원격 네트워크로 향하는 VPC의 트래픽이 가상 프라이빗 게이트웨이를 통해서, VPN 터널 중 하나를 따라 라우팅된다. 라우팅 테이블의 경로 전파가 자동으로 네트워크 경로를 테이블로 전파하도록 할 수 있다.



### 4.3 VPN 터널ㄹ 엔드포인트 업데이트 중 라우팅



### 4.4 IPv4 및 IPv4 트래픽



# Client Virtual Private Network [Client VPN]

AWS Client VPN은 온프레미스 네트워크의 AWS 리소스와 리소스에 안전하게 액세스할 수 있는 관리형 클라이언트 기반 VPN 서비스이다. OpenVPN 기반 VPN 클라이언트를 사용하여 어떤 위치에서든 제약없이 리소스에 액세스할 수 있다.

---

# ETC.참조

- [Virtual Private Network Offical Docs](https://docs.aws.amazon.com/ko_kr/vpn/latest/s2svpn/how_it_works.html)
  - [Transit Gateway](https://docs.aws.amazon.com/ko_kr/vpc/latest/tgw/what-is-transit-gateway.html)
    - [Transit Gateway Workflow](https://docs.aws.amazon.com/ko_kr/vpc/latest/tgw/how-transit-gateways-work.html)
  - [Site-to-Site VPN Traffic](https://docs.aws.amazon.com/ko_kr/vpn/latest/s2svpn/ipv4-ipv6.html)
  - [Routing Table](https://docs.aws.amazon.com/ko_kr/vpc/latest/userguide/VPC_Route_Tables.html)
  - [Customer Gateway Device](https://docs.aws.amazon.com/ko_kr/vpn/latest/s2svpn/your-cgw.html)
    - [Customer Gateway Option](https://docs.aws.amazon.com/ko_kr/vpn/latest/s2svpn/cgw-options.html)
- [Client Virtual Private Network Offical Docs](https://docs.aws.amazon.com/ko_kr/vpn/latest/clientvpn-admin/what-is.html)