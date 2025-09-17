# SingleAggregatedConnectionResponseDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BytesSentByClient** | Pointer to **int64** | The total number of bytes sent by the client over the given period. | [optional] 
**BytesSentByServer** | Pointer to **int64** | The total number of bytes sent by the server over the given period. | [optional] 
**GroupBys** | Pointer to **map[string][]string** | The key, value pairs for each group by. | [optional] 
**PacketsSentByClient** | Pointer to **int64** | The total number of packets sent by the client over the given period. | [optional] 
**PacketsSentByServer** | Pointer to **int64** | The total number of packets sent by the server over the given period. | [optional] 
**RttMicroSeconds** | Pointer to **int64** | Measured as TCP smoothed round trip time in microseconds (the time between a TCP frame being sent and acknowledged). | [optional] 
**TcpClosedConnections** | Pointer to **int64** | The number of TCP connections in a closed state. Measured in connections per second from the client. | [optional] 
**TcpEstablishedConnections** | Pointer to **int64** | The number of TCP connections in an established state. Measured in connections per second from the client. | [optional] 
**TcpRefusals** | Pointer to **int64** | The number of TCP connections that were refused by the server. Typically this indicates an attempt to connect to an IP/port that is not receiving connections, or a firewall/security misconfiguration. | [optional] 
**TcpResets** | Pointer to **int64** | The number of TCP connections that were reset by the server. | [optional] 
**TcpRetransmits** | Pointer to **int64** | TCP Retransmits represent detected failures that are retransmitted to ensure delivery. Measured in count of retransmits from the client. | [optional] 
**TcpTimeouts** | Pointer to **int64** | The number of TCP connections that timed out from the perspective of the operating system. This can indicate general connectivity and latency issues. | [optional] 

## Methods

### NewSingleAggregatedConnectionResponseDataAttributes

`func NewSingleAggregatedConnectionResponseDataAttributes() *SingleAggregatedConnectionResponseDataAttributes`

NewSingleAggregatedConnectionResponseDataAttributes instantiates a new SingleAggregatedConnectionResponseDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSingleAggregatedConnectionResponseDataAttributesWithDefaults

`func NewSingleAggregatedConnectionResponseDataAttributesWithDefaults() *SingleAggregatedConnectionResponseDataAttributes`

NewSingleAggregatedConnectionResponseDataAttributesWithDefaults instantiates a new SingleAggregatedConnectionResponseDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBytesSentByClient

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetBytesSentByClient() int64`

GetBytesSentByClient returns the BytesSentByClient field if non-nil, zero value otherwise.

### GetBytesSentByClientOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetBytesSentByClientOk() (*int64, bool)`

GetBytesSentByClientOk returns a tuple with the BytesSentByClient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBytesSentByClient

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetBytesSentByClient(v int64)`

SetBytesSentByClient sets BytesSentByClient field to given value.

### HasBytesSentByClient

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasBytesSentByClient() bool`

HasBytesSentByClient returns a boolean if a field has been set.

### GetBytesSentByServer

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetBytesSentByServer() int64`

GetBytesSentByServer returns the BytesSentByServer field if non-nil, zero value otherwise.

### GetBytesSentByServerOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetBytesSentByServerOk() (*int64, bool)`

GetBytesSentByServerOk returns a tuple with the BytesSentByServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBytesSentByServer

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetBytesSentByServer(v int64)`

SetBytesSentByServer sets BytesSentByServer field to given value.

### HasBytesSentByServer

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasBytesSentByServer() bool`

HasBytesSentByServer returns a boolean if a field has been set.

### GetGroupBys

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetGroupBys() map[string][]string`

GetGroupBys returns the GroupBys field if non-nil, zero value otherwise.

### GetGroupBysOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetGroupBysOk() (*map[string][]string, bool)`

GetGroupBysOk returns a tuple with the GroupBys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBys

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetGroupBys(v map[string][]string)`

SetGroupBys sets GroupBys field to given value.

### HasGroupBys

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasGroupBys() bool`

HasGroupBys returns a boolean if a field has been set.

### GetPacketsSentByClient

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetPacketsSentByClient() int64`

GetPacketsSentByClient returns the PacketsSentByClient field if non-nil, zero value otherwise.

### GetPacketsSentByClientOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetPacketsSentByClientOk() (*int64, bool)`

GetPacketsSentByClientOk returns a tuple with the PacketsSentByClient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPacketsSentByClient

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetPacketsSentByClient(v int64)`

SetPacketsSentByClient sets PacketsSentByClient field to given value.

### HasPacketsSentByClient

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasPacketsSentByClient() bool`

HasPacketsSentByClient returns a boolean if a field has been set.

### GetPacketsSentByServer

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetPacketsSentByServer() int64`

GetPacketsSentByServer returns the PacketsSentByServer field if non-nil, zero value otherwise.

### GetPacketsSentByServerOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetPacketsSentByServerOk() (*int64, bool)`

GetPacketsSentByServerOk returns a tuple with the PacketsSentByServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPacketsSentByServer

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetPacketsSentByServer(v int64)`

SetPacketsSentByServer sets PacketsSentByServer field to given value.

### HasPacketsSentByServer

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasPacketsSentByServer() bool`

HasPacketsSentByServer returns a boolean if a field has been set.

### GetRttMicroSeconds

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetRttMicroSeconds() int64`

GetRttMicroSeconds returns the RttMicroSeconds field if non-nil, zero value otherwise.

### GetRttMicroSecondsOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetRttMicroSecondsOk() (*int64, bool)`

GetRttMicroSecondsOk returns a tuple with the RttMicroSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRttMicroSeconds

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetRttMicroSeconds(v int64)`

SetRttMicroSeconds sets RttMicroSeconds field to given value.

### HasRttMicroSeconds

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasRttMicroSeconds() bool`

HasRttMicroSeconds returns a boolean if a field has been set.

### GetTcpClosedConnections

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpClosedConnections() int64`

GetTcpClosedConnections returns the TcpClosedConnections field if non-nil, zero value otherwise.

### GetTcpClosedConnectionsOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpClosedConnectionsOk() (*int64, bool)`

GetTcpClosedConnectionsOk returns a tuple with the TcpClosedConnections field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpClosedConnections

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetTcpClosedConnections(v int64)`

SetTcpClosedConnections sets TcpClosedConnections field to given value.

### HasTcpClosedConnections

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasTcpClosedConnections() bool`

HasTcpClosedConnections returns a boolean if a field has been set.

### GetTcpEstablishedConnections

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpEstablishedConnections() int64`

GetTcpEstablishedConnections returns the TcpEstablishedConnections field if non-nil, zero value otherwise.

### GetTcpEstablishedConnectionsOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpEstablishedConnectionsOk() (*int64, bool)`

GetTcpEstablishedConnectionsOk returns a tuple with the TcpEstablishedConnections field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpEstablishedConnections

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetTcpEstablishedConnections(v int64)`

SetTcpEstablishedConnections sets TcpEstablishedConnections field to given value.

### HasTcpEstablishedConnections

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasTcpEstablishedConnections() bool`

HasTcpEstablishedConnections returns a boolean if a field has been set.

### GetTcpRefusals

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpRefusals() int64`

GetTcpRefusals returns the TcpRefusals field if non-nil, zero value otherwise.

### GetTcpRefusalsOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpRefusalsOk() (*int64, bool)`

GetTcpRefusalsOk returns a tuple with the TcpRefusals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpRefusals

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetTcpRefusals(v int64)`

SetTcpRefusals sets TcpRefusals field to given value.

### HasTcpRefusals

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasTcpRefusals() bool`

HasTcpRefusals returns a boolean if a field has been set.

### GetTcpResets

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpResets() int64`

GetTcpResets returns the TcpResets field if non-nil, zero value otherwise.

### GetTcpResetsOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpResetsOk() (*int64, bool)`

GetTcpResetsOk returns a tuple with the TcpResets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpResets

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetTcpResets(v int64)`

SetTcpResets sets TcpResets field to given value.

### HasTcpResets

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasTcpResets() bool`

HasTcpResets returns a boolean if a field has been set.

### GetTcpRetransmits

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpRetransmits() int64`

GetTcpRetransmits returns the TcpRetransmits field if non-nil, zero value otherwise.

### GetTcpRetransmitsOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpRetransmitsOk() (*int64, bool)`

GetTcpRetransmitsOk returns a tuple with the TcpRetransmits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpRetransmits

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetTcpRetransmits(v int64)`

SetTcpRetransmits sets TcpRetransmits field to given value.

### HasTcpRetransmits

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasTcpRetransmits() bool`

HasTcpRetransmits returns a boolean if a field has been set.

### GetTcpTimeouts

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpTimeouts() int64`

GetTcpTimeouts returns the TcpTimeouts field if non-nil, zero value otherwise.

### GetTcpTimeoutsOk

`func (o *SingleAggregatedConnectionResponseDataAttributes) GetTcpTimeoutsOk() (*int64, bool)`

GetTcpTimeoutsOk returns a tuple with the TcpTimeouts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpTimeouts

`func (o *SingleAggregatedConnectionResponseDataAttributes) SetTcpTimeouts(v int64)`

SetTcpTimeouts sets TcpTimeouts field to given value.

### HasTcpTimeouts

`func (o *SingleAggregatedConnectionResponseDataAttributes) HasTcpTimeouts() bool`

HasTcpTimeouts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


