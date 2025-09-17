# ConnectionEnv

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConnectionGroups** | Pointer to [**[]ConnectionGroup**](ConnectionGroup.md) | The &#x60;ConnectionEnv&#x60; &#x60;connectionGroups&#x60;. | [optional] 
**Connections** | Pointer to [**[]Connection**](Connection.md) | The &#x60;ConnectionEnv&#x60; &#x60;connections&#x60;. | [optional] 
**Env** | [**ConnectionEnvEnv**](ConnectionEnvEnv.md) |  | 

## Methods

### NewConnectionEnv

`func NewConnectionEnv(env ConnectionEnvEnv, ) *ConnectionEnv`

NewConnectionEnv instantiates a new ConnectionEnv object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConnectionEnvWithDefaults

`func NewConnectionEnvWithDefaults() *ConnectionEnv`

NewConnectionEnvWithDefaults instantiates a new ConnectionEnv object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConnectionGroups

`func (o *ConnectionEnv) GetConnectionGroups() []ConnectionGroup`

GetConnectionGroups returns the ConnectionGroups field if non-nil, zero value otherwise.

### GetConnectionGroupsOk

`func (o *ConnectionEnv) GetConnectionGroupsOk() (*[]ConnectionGroup, bool)`

GetConnectionGroupsOk returns a tuple with the ConnectionGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionGroups

`func (o *ConnectionEnv) SetConnectionGroups(v []ConnectionGroup)`

SetConnectionGroups sets ConnectionGroups field to given value.

### HasConnectionGroups

`func (o *ConnectionEnv) HasConnectionGroups() bool`

HasConnectionGroups returns a boolean if a field has been set.

### GetConnections

`func (o *ConnectionEnv) GetConnections() []Connection`

GetConnections returns the Connections field if non-nil, zero value otherwise.

### GetConnectionsOk

`func (o *ConnectionEnv) GetConnectionsOk() (*[]Connection, bool)`

GetConnectionsOk returns a tuple with the Connections field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnections

`func (o *ConnectionEnv) SetConnections(v []Connection)`

SetConnections sets Connections field to given value.

### HasConnections

`func (o *ConnectionEnv) HasConnections() bool`

HasConnections returns a boolean if a field has been set.

### GetEnv

`func (o *ConnectionEnv) GetEnv() ConnectionEnvEnv`

GetEnv returns the Env field if non-nil, zero value otherwise.

### GetEnvOk

`func (o *ConnectionEnv) GetEnvOk() (*ConnectionEnvEnv, bool)`

GetEnvOk returns a tuple with the Env field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnv

`func (o *ConnectionEnv) SetEnv(v ConnectionEnvEnv)`

SetEnv sets Env field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


