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



# Client Virtual Private Network [Client VPN]




---

# ETC.참조

- [Virtual Private Network Offical Docs](https://docs.aws.amazon.com/ko_kr/vpn/latest/s2svpn/how_it_works.html)
  - [Transit Gateway](https://docs.aws.amazon.com/ko_kr/vpc/latest/tgw/what-is-transit-gateway.html)
  - [Site-to-Site VPN Traffic](https://docs.aws.amazon.com/ko_kr/vpn/latest/s2svpn/ipv4-ipv6.html)
- [Client Virtual Private Network Offical Docs](https://docs.aws.amazon.com/ko_kr/vpn/latest/clientvpn-admin/what-is.html)