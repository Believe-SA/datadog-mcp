# AzureTenantUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AppClientId** | Pointer to **string** | The Client ID, also known as the Application ID in Azure, is a unique identifier for an application. It&#39;s used to identify the application during the authentication process. Your Application (client) ID is listed in the application&#39;s overview page. You can navigate to your application via the Azure Directory.  | [optional] 
**ClientSecret** | Pointer to **string** | The Client Secret is a confidential piece of information known only to the application and Azure AD. It&#39;s used to prove the application&#39;s identity. Your Client Secret is available from the application’s secrets page. You can navigate to your application via the Azure Directory. | [optional] 
**CustomScopes** | Pointer to **string** | If provided, the custom scope to be requested from Microsoft when acquiring an OAuth 2 access token. This custom scope is used only in conjunction with the HTTP action. A resource&#39;s scope is constructed by using the identifier URI for the resource and .default, separated by a forward slash (/) as follows:{identifierURI}/.default. | [optional] 
**TenantId** | Pointer to **string** | The Tenant ID, also known as the Directory ID in Azure, is a unique identifier that represents an Azure AD instance. Your Tenant ID (Directory ID) is listed in your Active Directory overview page under the &#39;Tenant information&#39; section. | [optional] 
**Type** | [**AzureTenantType**](AzureTenantType.md) |  | 

## Methods

### NewAzureTenantUpdate

`func NewAzureTenantUpdate(type_ AzureTenantType, ) *AzureTenantUpdate`

NewAzureTenantUpdate instantiates a new AzureTenantUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureTenantUpdateWithDefaults

`func NewAzureTenantUpdateWithDefaults() *AzureTenantUpdate`

NewAzureTenantUpdateWithDefaults instantiates a new AzureTenantUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAppClientId

`func (o *AzureTenantUpdate) GetAppClientId() string`

GetAppClientId returns the AppClientId field if non-nil, zero value otherwise.

### GetAppClientIdOk

`func (o *AzureTenantUpdate) GetAppClientIdOk() (*string, bool)`

GetAppClientIdOk returns a tuple with the AppClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppClientId

`func (o *AzureTenantUpdate) SetAppClientId(v string)`

SetAppClientId sets AppClientId field to given value.

### HasAppClientId

`func (o *AzureTenantUpdate) HasAppClientId() bool`

HasAppClientId returns a boolean if a field has been set.

### GetClientSecret

`func (o *AzureTenantUpdate) GetClientSecret() string`

GetClientSecret returns the ClientSecret field if non-nil, zero value otherwise.

### GetClientSecretOk

`func (o *AzureTenantUpdate) GetClientSecretOk() (*string, bool)`

GetClientSecretOk returns a tuple with the ClientSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientSecret

`func (o *AzureTenantUpdate) SetClientSecret(v string)`

SetClientSecret sets ClientSecret field to given value.

### HasClientSecret

`func (o *AzureTenantUpdate) HasClientSecret() bool`

HasClientSecret returns a boolean if a field has been set.

### GetCustomScopes

`func (o *AzureTenantUpdate) GetCustomScopes() string`

GetCustomScopes returns the CustomScopes field if non-nil, zero value otherwise.

### GetCustomScopesOk

`func (o *AzureTenantUpdate) GetCustomScopesOk() (*string, bool)`

GetCustomScopesOk returns a tuple with the CustomScopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomScopes

`func (o *AzureTenantUpdate) SetCustomScopes(v string)`

SetCustomScopes sets CustomScopes field to given value.

### HasCustomScopes

`func (o *AzureTenantUpdate) HasCustomScopes() bool`

HasCustomScopes returns a boolean if a field has been set.

### GetTenantId

`func (o *AzureTenantUpdate) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *AzureTenantUpdate) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *AzureTenantUpdate) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.

### HasTenantId

`func (o *AzureTenantUpdate) HasTenantId() bool`

HasTenantId returns a boolean if a field has been set.

### GetType

`func (o *AzureTenantUpdate) GetType() AzureTenantType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AzureTenantUpdate) GetTypeOk() (*AzureTenantType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AzureTenantUpdate) SetType(v AzureTenantType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


