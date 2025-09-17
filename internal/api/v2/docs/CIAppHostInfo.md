# CIAppHostInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Hostname** | Pointer to **string** | FQDN of the host. | [optional] 
**Labels** | Pointer to **[]string** | A list of labels used to select or identify the node. | [optional] 
**Name** | Pointer to **string** | Name for the host. | [optional] 
**Workspace** | Pointer to **string** | The path where the code is checked out. | [optional] 

## Methods

### NewCIAppHostInfo

`func NewCIAppHostInfo() *CIAppHostInfo`

NewCIAppHostInfo instantiates a new CIAppHostInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppHostInfoWithDefaults

`func NewCIAppHostInfoWithDefaults() *CIAppHostInfo`

NewCIAppHostInfoWithDefaults instantiates a new CIAppHostInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHostname

`func (o *CIAppHostInfo) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *CIAppHostInfo) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *CIAppHostInfo) SetHostname(v string)`

SetHostname sets Hostname field to given value.

### HasHostname

`func (o *CIAppHostInfo) HasHostname() bool`

HasHostname returns a boolean if a field has been set.

### GetLabels

`func (o *CIAppHostInfo) GetLabels() []string`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *CIAppHostInfo) GetLabelsOk() (*[]string, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *CIAppHostInfo) SetLabels(v []string)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *CIAppHostInfo) HasLabels() bool`

HasLabels returns a boolean if a field has been set.

### GetName

`func (o *CIAppHostInfo) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CIAppHostInfo) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CIAppHostInfo) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CIAppHostInfo) HasName() bool`

HasName returns a boolean if a field has been set.

### GetWorkspace

`func (o *CIAppHostInfo) GetWorkspace() string`

GetWorkspace returns the Workspace field if non-nil, zero value otherwise.

### GetWorkspaceOk

`func (o *CIAppHostInfo) GetWorkspaceOk() (*string, bool)`

GetWorkspaceOk returns a tuple with the Workspace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspace

`func (o *CIAppHostInfo) SetWorkspace(v string)`

SetWorkspace sets Workspace field to given value.

### HasWorkspace

`func (o *CIAppHostInfo) HasWorkspace() bool`

HasWorkspace returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


