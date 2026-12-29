// Copyright 2026 Cryptlex LLP. All rights reserved.

package lexactivator

/*
#cgo linux,!arm64 LDFLAGS: -Wl,-Bstatic -L${SRCDIR}/libs/linux_amd64 -lLexActivator -Wl,-Bdynamic -lm -lstdc++ -lpthread
#cgo linux,arm64 LDFLAGS: -Wl,-Bstatic -L${SRCDIR}/libs/linux_arm64 -lLexActivator -Wl,-Bdynamic -lm -lstdc++ -lpthread
#cgo darwin LDFLAGS: -L${SRCDIR}/libs/darwin_amd64 -lLexActivator -lc++ -framework CoreFoundation -framework SystemConfiguration -framework Security
#cgo windows LDFLAGS: -L${SRCDIR}/libs/windows_amd64 -lLexActivator
#include "lexactivator/LexActivator.h"
#include <stdlib.h>
void licenseCallbackCgoGateway(int status);
void releaseUpdateCallbackCgoGateway(int status);
#ifdef _WIN32
void newReleaseUpdateCallbackCgoGateway(int status, unsigned short* releaseJson, void* unused);
#else
void newReleaseUpdateCallbackCgoGateway(int status, const char* releaseJson, void* unused);
#endif
*/
import "C"
import (
	"encoding/json"
	"runtime"
	"strings"
	"unsafe"
)

// Adds "Go/<version>" to the User-Agent of the native library's requests. runtime.Version()
// is "go1.23.4" or "devel go1.24-abc1234 ..."; its first word, without "go", is the version.
// A devel build is not a release, so it sends just "Go".
func init() {
	version := strings.TrimPrefix(strings.SplitN(runtime.Version(), " ", 2)[0], "go")
	if version == "devel" {
		version = ""
	}
	runtimeInfo := "Go/" + version
	cRuntimeInfo := goToCString(runtimeInfo)
	C.SetRuntimeInfoInternal(cRuntimeInfo)
	freeCString(cRuntimeInfo)
}

type callbackType func(int)
type releaseCallbackType func(int, *Release, interface{})

const (
	LA_USER      uint = 1
	LA_SYSTEM    uint = 2
   LA_ALL_USERS uint = 3
	LA_IN_MEMORY uint = 4
)

const (
   LA_RELEASES_ALL     uint = 1
   LA_RELEASES_ALLOWED uint = 2
)

const (
	LA_RESOURCE_TYPE_PRODUCT          uint = 1
	LA_RESOURCE_TYPE_LICENSE          uint = 2
	LA_RESOURCE_TYPE_USER             uint = 4
	LA_RESOURCE_TYPE_ACTIVATION       uint = 8
	LA_RESOURCE_TYPE_TRIAL_ACTIVATION uint = 16
	LA_RESOURCE_TYPE_ORGANIZATION     uint = 32
)

var licenseCallbackFuncion callbackType

var legacyReleaseCallbackFunction callbackType

var releaseCallbackFunction releaseCallbackType

var releaseCallbackFunctionUserData interface {}

//export licenseCallbackWrapper
func licenseCallbackWrapper(status int) {
	if licenseCallbackFuncion != nil {
		licenseCallbackFuncion(status)
	}
}

//export releaseUpdateCallbackWrapper
func releaseUpdateCallbackWrapper(status int) {
	if legacyReleaseCallbackFunction != nil {
		legacyReleaseCallbackFunction(status)
	}
}

// SetProductFile sets the absolute path of the Product.dat file.
//
// This function must be called on every start of your program
// before any other functions are called.
//
// Deprecated: This function is deprecated. Use SetProductData() instead.
//
// Parameters:
//   - filePath: absolute path of the product file (Product.dat)
//
// Return codes:
//   LA_OK, LA_E_FILE_PATH, LA_E_PRODUCT_FILE
//
// Note: If this function fails to set the path of product file, none of the
// other functions will work.
func SetProductFile(filePath string) int {
	cFilePath := goToCString(filePath)
	status := C.SetProductFile(cFilePath)
	freeCString(cFilePath)
	return int(status)
}

// SetProductData embeds the Product.dat file in the application.
//
// It can be used instead of SetProductFile() in case you want
// to embed the Product.dat file in your application.
//
// This function must be called on every start of your program
// before any other functions are called.
//
// Parameters:
//   - productData: content of the Product.dat file
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_DATA
//
// NOTE: If this function fails to set the product data, none of the
// other functions will work.
func SetProductData(productData string) int {
	cProductData := goToCString(productData)
	status := C.SetProductData(cProductData)
	freeCString(cProductData)
	return int(status)
}

// SetProductId sets the product id of your application.
//
// This function must be called on every start of your program before
// any other functions are called, with the exception of SetProductFile()
// or SetProductData() function.
//
// Parameters:
//   - productId: the unique product id of your application as mentioned
//     on the product page in the dashboard.
//
//   - flags: depending on your application's requirements, choose one of 
//     the following values: LA_USER, LA_SYSTEM, LA_IN_MEMORY, LA_ALL_USERS.
//
//     LA_USER: This flag indicates that the application does not require
//     admin or root permissions to run.
//
//     LA_SYSTEM: This flag indicates that the application must be run with admin or 
//     root permissions.
//
//     LA_IN_MEMORY: This flag will store activation data in memory. Thus, requires 
//     re-activation on every start of the application and should only be used in floating
//     licenses.
//
//     LA_ALL_USERS: This flag is specifically designed for Windows and should be used 
//     for system-wide activations.
//
// Return codes: 
//   LA_OK, LA_E_WMIC, LA_E_PRODUCT_FILE, LA_E_PRODUCT_DATA, LA_E_PRODUCT_ID, LA_E_SYSTEM_PERMISSION
//
// NOTE: If this function fails to set the product id, none of the other
// functions will work.
func SetProductId(productId string, flags uint) int {
	cProductId := goToCString(productId)
	cFlags := (C.uint)(flags)
	status := C.SetProductId(cProductId, cFlags)
	freeCString(cProductId)
	return int(status)
}

// SetDataDirectory In case you want to change the default directory used by LexActivator to
// store the activation data on Linux and macOS, this function can be used to
// set a different directory.
//
// If you decide to use this function, then it must be called on every start of
// your program before calling SetProductFile() or SetProductData() function.
//
// Please ensure that the directory exists and your app has read and write
// permissions in the directory.
//
// Parameters:
//   - directoryPath: absolute path of the directory.
//
// Return Codes: 
//   LA_OK
//   LA_E_FILE_PERMISSION
func SetDataDirectory(directoryPath string) int {
	cDirectoryPath := goToCString(directoryPath)
	status := C.SetDataDirectory(cDirectoryPath)
	freeCString(cDirectoryPath)
	return int(status)
}

// SetDebugMode enables network logs.
//
// This function should be used for network testing only in case of network errors.
// By default logging is disabled.
//
// This function generates the lexactivator-logs.log file in the same directory
// where the application is running.
//
// Parameters :
//   - enable: 0 or 1 to disable or enable logging.
//
// Return Codes: 
//   LA_OK
func SetDebugMode(enable uint) int {
   cEnable := (C.uint)(enable)
   status := C.SetDebugMode(cEnable)
   return int(status)
}

// SetCacheMode enables or disables in-memory caching for LexActivator.
//
// This function is designed to control caching
// behavior to suit specific application requirements. Caching is enabled by default to enhance performance.
//
// Disabling caching is recommended in environments where multiple processes access the same license on a
// single machine and require real-time updates to the license state.
//
// Parameters :
//   - enable: false or true to disable or enable in-memory caching.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID
func SetCacheMode(enable bool) int {
	var cEnable C.uint
	if enable {
		cEnable = 1
	} else {
		cEnable = 0
	}
	status := C.SetCacheMode(cEnable)
	return int(status)
}

// SetCustomDeviceFingerprint In case you don't want to use the LexActivator's advanced
// device fingerprinting algorithm, this function can be used to set a custom
// device fingerprint.
//
// If you decide to use your own custom device fingerprint then this function must be
// called on every start of your program immediately after calling SetProductFile()
// or SetProductData() function.
//
// The license fingerprint matching strategy is ignored if this function is used.
//
// Parameters:
//   - fingerprint: string of minimum length 64 characters and maximum length 256 characters.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_CUSTOM_FINGERPRINT_LENGTH
func SetCustomDeviceFingerprint(fingerprint string) int {
	cFingerprint := goToCString(fingerprint)
	status := C.SetCustomDeviceFingerprint(cFingerprint)
	freeCString(cFingerprint)
	return int(status)
}

// SetLicenseKey sets the license key required to activate the license.
//
// Parameters:
//   - licenseKey: a valid license key.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY
func SetLicenseKey(licenseKey string) int {
	cLicenseKey := goToCString(licenseKey)
	status := C.SetLicenseKey(cLicenseKey)
	freeCString(cLicenseKey)
	return int(status)
}

// SetLicenseUserCredential sets the license user email and password for authentication.

// This function must be called before ActivateLicense() or IsLicenseGenuine()
// function if 'requireAuthentication' property of the license is set to true.
//
// Deprecated: This function is deprecated. Use AuthenticateUser() instead.
//
// Parameters:
//   - email: user email address.
//   - password: user password.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY
func SetLicenseUserCredential(email string, password string) int {
	cEmail := goToCString(email)
	cPassword := goToCString(password)
	status := C.SetLicenseUserCredential(cEmail, cPassword)
	freeCString(cEmail)
	freeCString(cPassword)
	return int(status)
}

// SetLicenseCallback sets the license callback.
//
// Whenever the server sync occurs in a separate thread, and server returns the response,
// license callback function gets invoked with the following status codes:
// LA_OK, LA_EXPIRED, LA_SUSPENDED,
// LA_E_REVOKED, LA_E_ACTIVATION_NOT_FOUND, LA_E_MACHINE_FINGERPRINT
// LA_E_AUTHENTICATION_FAILED, LA_E_COUNTRY, LA_E_INET, LA_E_SERVER,
// LA_E_RATE_LIMIT, LA_E_IP
//
// Parameters:
//   - callback: name of the callback function
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY
func SetLicenseCallback(callbackFunction func(int)) int {
	status := C.SetLicenseCallback((C.CallbackType)(unsafe.Pointer(C.licenseCallbackCgoGateway)))
	licenseCallbackFuncion = callbackFunction
	return int(status)
}

// SetActivationLeaseDuration sets the lease duration for the activation.
//
// The activation lease duration is honoured when the allow client
// lease duration property is enabled.
//
// Parameters:
//   - leaseDuration: value of the lease duration. A value of -1 indicates unlimited
//   lease duration.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY
func SetActivationLeaseDuration(leaseDuration int64) int {
   cLeaseDuration := (C.int64_t)(leaseDuration)
   status := C.SetActivationLeaseDuration(cLeaseDuration)
   return int(status)
}

// SetActivationMetadata sets the activation metadata.
//
// The metadata appears along with the activation details of the license
// in dashboard.
//
// Parameters:
//   - key: string of maximum length 256 characters with utf-8 encoding.
//   - value: string of maximum length 4096 characters with utf-8 encoding.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_METADATA_KEY_LENGTH, LA_E_METADATA_VALUE_LENGTH, LA_E_ACTIVATION_METADATA_LIMIT
func SetActivationMetadata(key string, value string) int {
	cKey := goToCString(key)
	cValue := goToCString(value)
	status := C.SetActivationMetadata(cKey, cValue)
	freeCString(cKey)
	freeCString(cValue)
	return int(status)
}

// SetTrialActivationMetadata sets the trial activation metadata.
//
// The metadata appears along with the trial activation details of the product
// in dashboard.
//
// Parameters:
//   - key: string of maximum length 256 characters with utf-8 encoding.
//   - value: string of maximum length 4096 characters with utf-8 encoding.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_METADATA_KEY_LENGTH, LA_E_METADATA_VALUE_LENGTH, LA_E_TRIAL_ACTIVATION_METADATA_LIMIT
func SetTrialActivationMetadata(key string, value string) int {
	cKey := goToCString(key)
	cValue := goToCString(value)
	status := C.SetTrialActivationMetadata(cKey, cValue)
	freeCString(cKey)
	freeCString(cValue)
	return int(status)
}

// SetCustomAttribute sets the value of the custom attribute for the specified resource type.
//
// If the custom attribute is required, this function must be called before the
// license or trial is activated.
//
// GetCustomAttribute() does not return the value until the license or trial has
// been activated or synced.
//
// Setting an existing custom attribute overwrites its value. A value cannot be
// removed, but an empty string is a valid value.
//
// A license custom attribute must grant the application read-write access.
// Activation custom attributes are always read-write. Setting a read-only license
// custom attribute returns LA_E_CUSTOM_ATTRIBUTE_ACCESS_DENIED.
//
// Parameters:
//   - resourceType: the resource on which to set the custom attribute. Pass exactly one of the
//     following values: LA_RESOURCE_TYPE_LICENSE, LA_RESOURCE_TYPE_ACTIVATION,
//     LA_RESOURCE_TYPE_TRIAL_ACTIVATION. Combining the values using the bitwise OR operator
//     is not supported. The product, user and organization custom attributes cannot be set
//     by the application and return LA_E_CUSTOM_ATTRIBUTE_RESOURCE_TYPE_INVALID.
//
//     LA_RESOURCE_TYPE_LICENSE: Sets the custom attribute on the license. The value appears
//     along with the license details in the dashboard.
//
//     LA_RESOURCE_TYPE_ACTIVATION: Sets the custom attribute on the activation. The value
//     appears along with the activation details of the license in the dashboard.
//
//     LA_RESOURCE_TYPE_TRIAL_ACTIVATION: Sets the custom attribute on the trial activation.
//     The value appears along with the trial activation details of the product in the dashboard.
//
//   - name: name of the custom attribute.
//   - value: string of maximum length 1024 characters with utf-8 encoding.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_CUSTOM_ATTRIBUTE_RESOURCE_TYPE_INVALID,
//   LA_E_CUSTOM_ATTRIBUTE_NAME_LENGTH, LA_E_CUSTOM_ATTRIBUTE_VALUE_LENGTH,
//   LA_E_CUSTOM_ATTRIBUTE_LIMIT, LA_E_CUSTOM_ATTRIBUTE_ACCESS_DENIED
func SetCustomAttribute(resourceType uint, name string, value string) int {
	cResourceType := (C.uint)(resourceType)
	cName := goToCString(name)
	cValue := goToCString(value)
	status := C.SetCustomAttribute(cResourceType, cName, cValue)
	freeCString(cName)
	freeCString(cValue)
	return int(status)
}

// SetAppVersion sets the current app version of your application.
//
// The app version appears along with the activation details in dashboard. It
// is also used to generate app analytics.
//
// Deprecated: This function is deprecated. Use SetReleaseVersion() instead.
//
// Parameters:
//   - appVersion: string of maximum length 256 characters with utf-8 encoding.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_APP_VERSION_LENGTH
func SetAppVersion(appVersion string) int {
	cAppVersion := goToCString(appVersion)
	status := C.SetAppVersion(cAppVersion)
	freeCString(cAppVersion)
	return int(status)
}

// SetReleaseVersion sets the current release version of your application.
//
// The release version appears along with the activation details in dashboard.
//
// Parameters:
//   - releaseVersion: string in following allowed formats: x.x, x.x.x, x.x.x.x
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_RELEASE_VERSION_FORMAT
func SetReleaseVersion(releaseVersion string) int {
	cReleaseVersion := goToCString(releaseVersion)
	status := C.SetReleaseVersion(cReleaseVersion)
	freeCString(cReleaseVersion)
	return int(status)
}

// SetReleasePublishedDate sets the release published date of your application.
//
// Parameters:
//   - releasePublishedDate: unix timestamp of release published date.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID
func SetReleasePublishedDate(releasePublishedDate uint) int {
   cReleasePublishedDate := (C.uint)(releasePublishedDate)
   status := C.SetReleasePublishedDate(cReleasePublishedDate)
   return int(status)
}

// SetReleasePlatform sets the release platform e.g. windows, macos, linux
//
// The release platform appears along with the activation details in dashboard.
//
// Parameters:
//   - releasePlatform: release platform e.g. windows, macos, linux
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_RELEASE_PLATFORM_LENGTH
func SetReleasePlatform(releasePlatform string) int {
	cReleasePlatform := goToCString(releasePlatform)
	status := C.SetReleasePlatform(cReleasePlatform)
	freeCString(cReleasePlatform)
	return int(status)
}

// SetReleaseChannel sets the release channel e.g. stable, beta
//
// The release channel appears along with the activation details in dashboard.
//
// Parameters:
//   - releaseChannel: release channel e.g. stable
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_RELEASE_CHANNEL_LENGTH
func SetReleaseChannel(releaseChannel string) int {
	cReleaseChannel := goToCString(releaseChannel)
	status := C.SetReleaseChannel(cReleaseChannel)
	freeCString(cReleaseChannel)
	return int(status)
}

// SetOfflineActivationRequestMeterAttributeUses sets the meter attribute uses for the offline activation request.
//
// This function should only be called before GenerateOfflineActivationRequest() function to set the meter attributes in case of offline activation.
//
// Parameters:
//   - name: name of the meter attribute
//   - uses: the uses value
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY
func SetOfflineActivationRequestMeterAttributeUses(name string, uses uint) int {
	cName := goToCString(name)
	cUses := (C.uint)(uses)
	status := C.SetOfflineActivationRequestMeterAttributeUses(cName, cUses)
	freeCString(cName)
	return int(status)
}

// SetNetworkProxy sets the network proxy to be used when contacting Cryptlex servers.
//
// The proxy format should be: [protocol://][username:password@]machine[:port]
//
// Following are some examples of the valid proxy strings:
//   - http://127.0.0.1:8000/
//   - http://user:pass@127.0.0.1:8000/
//   - socks5://127.0.0.1:8000/
//
// Parameters:
//   - proxy: proxy string having correct proxy format
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_NET_PROXY
//
// NOTE: Proxy settings of the computer are automatically detected. So, in most of the
// cases you don't need to care whether your user is behind a proxy server or not.
func SetNetworkProxy(proxy string) int {
	cProxy := goToCString(proxy)
	status := C.SetNetworkProxy(cProxy)
	freeCString(cProxy)
	return int(status)
}

// SetCryptlexHost in case you are running Cryptlex on-premise, you can set the
// host for your on-premise server.
//
// Parameters:
//   - host: the address of the Cryptlex on-premise server
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_HOST_URL
func SetCryptlexHost(host string) int {
	cHost := goToCString(host)
	status := C.SetCryptlexHost(cHost)
	freeCString(cHost)
	return int(status)
}

// SetTwoFactorAuthenticationCode sets the two-factor authentication code for the user authentication.
//
// Parameters:
//   - twoFactorAuthenticationCode: the 2FA code
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_TWO_FACTOR_AUTHENTICATION_CODE_INVALID
func SetTwoFactorAuthenticationCode(twoFactorAuthenticationCode string) int {
   cTwoFactorAuthenticationCode := goToCString(twoFactorAuthenticationCode)
   status := C.SetTwoFactorAuthenticationCode(cTwoFactorAuthenticationCode)
   freeCString(cTwoFactorAuthenticationCode)
   return int(status)
}

// SetTlsPeerVerification enables or disables TLS peer verification.
// 
// Use enable = true to explicitly enable verification. Use SetTlsTrustStore() to
// specify the certificate bundle or CA directory explicitly; otherwise the SDK
// probes the following standard system paths and uses the first one found:
// 
// CA bundle file candidates (CURLOPT_CAINFO), in order:
//  /etc/ssl/certs/ca-certificates.crt
//  /etc/pki/tls/certs/ca-bundle.crt
//  /etc/ssl/ca-bundle.pem
//  /etc/pki/tls/cacert.pem
//  /etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem
//  /etc/ssl/cert.pem
//  /etc/openssl/certs/ca-certificates.crt
//  /usr/local/etc/ssl/cert.pem
//  /usr/local/etc/openssl/cert.pem
//  /usr/local/share/certs/ca-root-nss.crt
// 
// CA directory candidates (CURLOPT_CAPATH), in order:
//  /etc/ssl/certs
//  /etc/pki/tls/certs
//  /etc/openssl/certs
// 
// NOTE: This function is only supported on Linux. On Linux, TLS/SSL peer
// verification is disabled by default; on all other platforms, it is enabled
// by default, and this function has no effect.
//
// Parameters:
//   - enable: true enables peer verification and false disables it.
//
// Return codes:
//   LA_OK
func SetTlsPeerVerification(enable bool) int {
	var cEnable C.uint
	if enable {
		cEnable = 1
	} else {
		cEnable = 0
	}
	status := C.SetTlsPeerVerification(cEnable)
	return int(status)
}

// SetTlsTrustStore specifies the certificate bundle file and/or CA directory the SDK uses
// to validate server certificates over HTTPS; if not called the standard system CA paths
// are probed automatically when verification is enabled. See SetTlsPeerVerification()
// for the list of candidate paths used during automatic resolution.
//
// When a path is provided, only the provided path(s) are used and the standard system
// paths are not added. Pass an empty string for any source you don't want to use. Passing
// empty strings for both arguments resets the trust store to the standard system paths.
//
// If either path is provided and does not exist, LA_E_FILE_PATH is returned and no
// change is made.
//
// NOTE: This function is only supported on Linux. It only configures the trust store;
// call SetTlsPeerVerification(true) to enable verification.
//
// Parameters:
//   - caBundleFilePath: path to a certificate bundle file (CURLOPT_CAINFO)
//   - caDirectoryPath: path to a directory of CA certificates (CURLOPT_CAPATH)
//
// Return codes:
//   LA_OK, LA_E_FILE_PATH
func SetTlsTrustStore(caBundleFilePath string, caDirectoryPath string) int {
	bundlePath := goToCString(caBundleFilePath)
	if caBundleFilePath == "" {
		freeCString(bundlePath)
		bundlePath = nil
	}
	directoryPath := goToCString(caDirectoryPath)
	if caDirectoryPath == "" {
		freeCString(directoryPath)
		directoryPath = nil
	}
	status := C.SetTlsTrustStore(bundlePath, directoryPath)
	freeCString(bundlePath)
	freeCString(directoryPath)
	return int(status)
}

// GetProductMetadata gets the product metadata as set in the dashboard.
//
// This is available for trial as well as license activations.
//
// Parameters:
//   - key: metadata key to retrieve the value
//   - value: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_METADATA_KEY_NOT_FOUND, LA_E_BUFFER_SIZE
func GetProductMetadata(key string, value *string) int {
	cKey := goToCString(key)
	var cValue = getCArray(bufferSize8192)
	status := C.GetProductMetadata(cKey, &cValue[0], bufferSize8192)
	*value = ctoGoString(&cValue[0], bufferSize8192)
	freeCString(cKey)
	return int(status)
}

// GetProductVersionName gets the product version name.
//
// Deprecated: This function is deprecated. Use GetLicenseEntitlementSetName() instead.
//
// Parameters:
//   - name: pointer to a buffer that receives the value of the string
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_PRODUCT_VERSION_NOT_LINKED, LA_E_BUFFER_SIZE
func GetProductVersionName(name *string) int {
	var cName = getCArray(bufferSize256)
	status := C.GetProductVersionName(&cName[0], bufferSize256)
	*name = ctoGoString(&cName[0], bufferSize256)
	return int(status)
}

// GetProductVersionDisplayName gets the product version display name.
//
// Deprecated: This function is deprecated. Use GetLicenseEntitlementSetDisplayName() instead.
//
// Parameters:
//   - displayName: pointer to a string that receives the value.
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_PRODUCT_VERSION_NOT_LINKED, LA_E_BUFFER_SIZE
func GetProductVersionDisplayName(displayName *string) int {
	var cDisplayName = getCArray(bufferSize256)
	status := C.GetProductVersionDisplayName(&cDisplayName[0], bufferSize256)
	*displayName = ctoGoString(&cDisplayName[0], bufferSize256)
	return int(status)
}

// GetProductVersionFeatureFlag gets the product version feature flag.
//
// Deprecated: This function is deprecated. Use GetFeatureEntitlement() instead.
//
// Parameters:
//   name - name of the feature flag
//   enabled - pointer to the integer that receives the value - 0 or 1
//   data - pointer to a buffer that receives the value of the string
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_PRODUCT_VERSION_NOT_LINKED, LA_E_FEATURE_FLAG_NOT_FOUND, LA_E_BUFFER_SIZE
func GetProductVersionFeatureFlag(name string, enabled *bool, data *string) int {
   cName := goToCString(name)
   var cEnabled C.uint
   var cData = getCArray(bufferSize4096)
   status := C.GetProductVersionFeatureFlag(cName, &cEnabled, &cData[0], bufferSize4096)
   freeCString(cName)
   *enabled = cEnabled > 0
   *data = ctoGoString(&cData[0], bufferSize4096)
   return int(status)
}

// GetLicenseEntitlementSetName gets the license entitlement set name.
//
// Parameters:
//   - name: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE, LA_E_ENTITLEMENT_SET_NOT_LINKED
func GetLicenseEntitlementSetName(name *string) int {
	var cName = getCArray(bufferSize256)
	status := C.GetLicenseEntitlementSetName(&cName[0], bufferSize256)
	*name = ctoGoString(&cName[0], bufferSize256)
	return int(status)
}

// GetLicenseEntitlementSetDisplayName gets the license entitlement set display name.
//
// Parameters:
//   - displayName: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE, LA_E_ENTITLEMENT_SET_NOT_LINKED
func GetLicenseEntitlementSetDisplayName(displayName *string) int {
	var cDisplayName = getCArray(bufferSize256)
	status := C.GetLicenseEntitlementSetDisplayName(&cDisplayName[0], bufferSize256)
	*displayName = ctoGoString(&cDisplayName[0], bufferSize256)
	return int(status)
}

// GetLicenseEntitlementSetTier gets the license entitlement set tier.
//
// Parameters:
//   - tier: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_ENTITLEMENT_SET_NOT_LINKED
func GetLicenseEntitlementSetTier(tier *int64) int {
	var cTier C.int64_t
	status := C.GetLicenseEntitlementSetTier(&cTier)
	*tier = int64(cTier)
	return int(status)
}

// GetFeatureEntitlements gets the feature entitlements associated with the license.
//
// Feature entitlements can be linked directly to a license (license feature entitlements) 
// or via entitlement sets. If a feature entitlement is defined in both, the value from 
// the license feature entitlement takes precedence, overriding the entitlement set value.
//
// Parameters:
//   - featureEntitlements: pointer to an array of FeatureEntitlement structs that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE, LA_E_FEATURE_ENTITLEMENTS_INVALID
func GetFeatureEntitlements(featureEntitlements *[]FeatureEntitlement) int {
   var cFeatureEntitlements = getCArray(bufferSizeMax)
   featureEntitlementsJson := ""
   status := C.GetFeatureEntitlementsInternal(&cFeatureEntitlements[0], bufferSizeMax)
   featureEntitlementsJson = strings.TrimRight(ctoGoString(&cFeatureEntitlements[0], bufferSizeMax), "\x00")
   if featureEntitlementsJson != "" {
      entitlements := []byte(featureEntitlementsJson)
      json.Unmarshal(entitlements, featureEntitlements)
   }
   return int(status)
}

// GetFeatureEntitlement gets the feature entitlement associated with the license.
//
// Feature entitlements can be linked directly to a license (license feature entitlements) 
// or via entitlement sets. If a feature entitlement is defined in both, the value from 
// the license feature entitlement takes precedence, overriding the entitlement set value.
//
// Parameters:
//   - featureName: name of the feature
//   - featureEntitlement: pointer to the FeatureEntitlement struct that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE, LA_E_FEATURE_ENTITLEMENT_NOT_FOUND, LA_E_FEATURE_ENTITLEMENTS_INVALID

func GetFeatureEntitlement(featureName string, featureEntitlement *FeatureEntitlement) int {
   cFeatureName := goToCString(featureName)
   var cFeatureEntitlement = getCArray(bufferSize2048)
   status := C.GetFeatureEntitlementInternal(cFeatureName, &cFeatureEntitlement[0], bufferSize2048)
   featureEntitlementJson := strings.TrimRight(ctoGoString(&cFeatureEntitlement[0], bufferSize2048), "\x00")
   if featureEntitlementJson != "" {
      entitlement := []byte(featureEntitlementJson)
      json.Unmarshal(entitlement, featureEntitlement)
   }
   freeCString(cFeatureName)
   return int(status)
}

// GetLicenseMetadata gets the license metadata as set in the dashboard.
//
// Parameters:
//   - key: metadata key to retrieve the value
//   - value: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_METADATA_KEY_NOT_FOUND, LA_E_BUFFER_SIZE
func GetLicenseMetadata(key string, value *string) int {
	cKey := goToCString(key)
	var cValue = getCArray(bufferSize4096)
	status := C.GetLicenseMetadata(cKey, &cValue[0], bufferSize4096)
	*value = ctoGoString(&cValue[0], bufferSize4096)
	freeCString(cKey)
	return int(status)
}

// GetLicenseMeterAttribute gets the license meter attribute allowed uses, total and gross uses.
//
// Parameters:
//   - name: name of the meter attribute
//   - allowedUses: pointer to the integer that receives the value. A value of -1 indicates unlimited allowed uses.
//   - totalUses: pointer to the integer that receives the value
//   - grossUses: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_METER_ATTRIBUTE_NOT_FOUND
func GetLicenseMeterAttribute(name string, allowedUses *int64, totalUses *uint64, grossUses *uint64) int {
	cName := goToCString(name)
	var cAllowedUses C.int64_t
	var cTotalUses C.uint64_t
	var cGrossUses C.uint64_t
	status := C.GetLicenseMeterAttribute(cName, &cAllowedUses, &cTotalUses, &cGrossUses)
	*allowedUses = int64(cAllowedUses)
	*totalUses = uint64(cTotalUses)
	*grossUses = uint64(cGrossUses)
	freeCString(cName)
	return int(status)
}

// GetLicenseKey gets the license key used for activation.
//
// Parameters:
//   licenseKey - pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_BUFFER_SIZE
func GetLicenseKey(licenseKey *string) int {
	var cLicenseKey = getCArray(bufferSize256)
	status := C.GetLicenseKey(&cLicenseKey[0], bufferSize256)
	*licenseKey = ctoGoString(&cLicenseKey[0], bufferSize256)
	return int(status)
}

// GetLicenseAllowedActivations gets the allowed activations of the license.
//
// Parameters:
//   - allowedActivations: pointer to the integer that receives the value.
//     A value of -1 indicates unlimited number of activations.
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED
func GetLicenseAllowedActivations(allowedActivations *int64) int {
	var cAllowedActivations C.int64_t
	status := C.GetLicenseAllowedActivations(&cAllowedActivations)
	*allowedActivations = int64(cAllowedActivations)
	return int(status)
}

// GetLicenseTotalActivations gets the total activations of the license.
//
// Parameters:
//   - totalActivations: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED
func GetLicenseTotalActivations(totalActivations *uint) int {
	var cTotalActivations C.uint
	status := C.GetLicenseTotalActivations(&cTotalActivations)
	*totalActivations = uint(cTotalActivations)
	return int(status)
}

// GetLicenseAllowedDeactivations gets the allowed deactivations of the license.
//
// Parameters:
//   - allowedDeactivations: pointer to the integer that receives the value.
//     A value of -1 indicates unlimited number of deactivations.
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED
func GetLicenseAllowedDeactivations(allowedDeactivations *int64) int {
	var cAllowedDeactivations C.int64_t
	status := C.GetLicenseAllowedDeactivations(&cAllowedDeactivations)
	*allowedDeactivations = int64(cAllowedDeactivations)
	return int(status)
}

// GetLicenseTotalDeactivations gets the total deactivations of the license.
//
// Parameters:
//   - totalDeactivations: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED
func GetLicenseTotalDeactivations(totalDeactivations *uint) int {
	var cTotalDeactivations C.uint
	status := C.GetLicenseTotalDeactivations(&cTotalDeactivations)
	*totalDeactivations = uint(cTotalDeactivations)
	return int(status)
}

// GetLicenseCreationDate gets the license creation date timestamp.
//
// Parameters:
//   - creationDate: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_TIME, LA_E_TIME_MODIFIED
func GetLicenseCreationDate(creationDate *uint) int {
   var cCreationDate C.uint
   status := C.GetLicenseCreationDate(&cCreationDate)
   *creationDate = uint(cCreationDate)
   return int(status)
}

// GetLicenseActivationDate gets the license activation date timestamp.
//
// Parameters:
//   - activationDate: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_TIME, LA_E_TIME_MODIFIED
func GetLicenseActivationDate(activationDate *uint) int {
   var cActivationDate C.uint
   status := C.GetLicenseActivationDate(&cActivationDate)
   *activationDate = uint(cActivationDate)
   return int(status)
}

// GetActivationCreationDate gets the activation creation date timestamp for the current activation.
//
// Parameters:
//   - activationCreationDate: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_TIME, LA_E_TIME_MODIFIED
func GetActivationCreationDate(activationCreationDate *uint) int {
   var cActivationCreationDate C.uint
   status := C.GetActivationCreationDate(&cActivationCreationDate)
   *activationCreationDate = uint(cActivationCreationDate)
   return int(status)
}

// GetActivationLastSyncedDate gets the activation last synced date timestamp.
//
// Parameters:
//   - activationLastSyncedDate: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_TIME, LA_E_TIME_MODIFIED
func GetActivationLastSyncedDate(activationLastSyncedDate *uint) int {
   var cActivationLastSyncedDate C.uint
   status := C.GetActivationLastSyncedDate(&cActivationLastSyncedDate)
   *activationLastSyncedDate = uint(cActivationLastSyncedDate)
   return int(status)
}

// GetLicenseExpiryDate gets the license expiry date timestamp.
//
// Parameters:
//   - expiryDate: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED
func GetLicenseExpiryDate(expiryDate *uint) int {
	var cExpiryDate C.uint
	status := C.GetLicenseExpiryDate(&cExpiryDate)
	*expiryDate = uint(cExpiryDate)
	return int(status)
}

// GetLicenseMaintenanceExpiryDate gets the license maintenance expiry date timestamp.
//
// Parameters:
//   - maintenanceExpiryDate: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_TIME, LA_E_TIME_MODIFIED
func GetLicenseMaintenanceExpiryDate(maintenanceExpiryDate *uint) int {
   var cMaintenanceExpiryDate C.uint
	status := C.GetLicenseMaintenanceExpiryDate(&cMaintenanceExpiryDate)
	*maintenanceExpiryDate = uint(cMaintenanceExpiryDate)
	return int(status)
}

// GetLicenseMaxAllowedReleaseVersion gets the maximum allowed release version of the license.
//
// Parameters:
//   - maxAllowedReleaseVersion: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_TIME, LA_E_TIME_MODIFIED
//   LA_E_BUFFER_SIZE
func GetLicenseMaxAllowedReleaseVersion(maxAllowedReleaseVersion *string) int {
	var cMaxAllowedReleaseVersion = getCArray(bufferSize256)
	status := C.GetLicenseMaxAllowedReleaseVersion(&cMaxAllowedReleaseVersion[0], bufferSize256)
	*maxAllowedReleaseVersion = ctoGoString(&cMaxAllowedReleaseVersion[0], bufferSize256)
	return int(status)
}

// GetLicenseUserEmail gets the email associated with license user.
//
// Parameters:
//   - email: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE
func GetLicenseUserEmail(email *string) int {
	var cEmail = getCArray(bufferSize256)
	status := C.GetLicenseUserEmail(&cEmail[0], bufferSize256)
	*email = ctoGoString(&cEmail[0], bufferSize256)
	return int(status)
}

// GetLicenseUserName gets the name associated with the license user.
//
// Parameters:
//   - name: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE
func GetLicenseUserName(name *string) int {
	var cName = getCArray(bufferSize1024)
	status := C.GetLicenseUserName(&cName[0], bufferSize1024)
	*name = ctoGoString(&cName[0], bufferSize1024)
	return int(status)
}

// GetLicenseUserCompany gets the company associated with the license user.
//
// Parameters:
//   - company: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE
func GetLicenseUserCompany(company *string) int {
	var cCompany = getCArray(bufferSize256)
	status := C.GetLicenseUserCompany(&cCompany[0], bufferSize256)
	*company = ctoGoString(&cCompany[0], bufferSize256)
	return int(status)
}

// GetLicenseUserMetadata gets the metadata associated with the license user.
//
// Parameters:
//   - key: metadata key to retrieve the value
//   - value: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_METADATA_KEY_NOT_FOUND, LA_E_BUFFER_SIZE
func GetLicenseUserMetadata(key string, value *string) int {
	cKey := goToCString(key)
	var cValue = getCArray(bufferSize4096)
	status := C.GetLicenseUserMetadata(cKey, &cValue[0], bufferSize4096)
	*value = ctoGoString(&cValue[0], bufferSize4096)
	freeCString(cKey)
	return int(status)
}

// GetLicenseOrganizationName gets the organization name associated with the license.
//
// Parameters:
//   - organizationName: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE
func GetLicenseOrganizationName(organizationName *string) int {
   var cOrganizationName = getCArray(bufferSize256)
   status := C.GetLicenseOrganizationName(&cOrganizationName[0], bufferSize256)
   *organizationName = ctoGoString(&cOrganizationName[0], bufferSize256)
   return int(status)
}

// GetLicenseOrganizationAddress gets the organization address associated with the license.
//
// Parameters:
//   - organizationAddress: pointer to the OrganizationAddress struct that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE
func GetLicenseOrganizationAddress(organizationAddress *OrganizationAddress) int {
   var cOrganizationAddress = getCArray(bufferSize4096)
   organizationAddressJson := ""
   status := C.GetLicenseOrganizationAddressInternal(&cOrganizationAddress[0], bufferSize4096)
   organizationAddressJson = strings.TrimRight(ctoGoString(&cOrganizationAddress[0], bufferSize4096), "\x00")
   if organizationAddressJson != "" {
      address := []byte(organizationAddressJson)
      json.Unmarshal(address, organizationAddress)
   }
   return int(status)
}

// GetUserLicenses gets the user licenses for the product.
//
// This function sends a network request to Cryptlex servers to get the licenses.
//
// Make sure AuthenticateUser() function is called before calling this function.
//
// Parameters:
//   - userLicenses: pointer to the array of UserLicense struct that receives the values of the user's licenses.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_INET, LA_E_SERVER, LA_E_RATE_LIMIT, LA_E_USER_NOT_AUTHENTICATED
//   LA_E_BUFFER_SIZE
func GetUserLicenses(userLicenses *[]UserLicense) int {
   var cUserLicenses = getCArray(bufferSizeMax)
   userLicensesJson := ""
   status := C.GetUserLicensesInternal(&cUserLicenses[0], bufferSizeMax)
   userLicensesJson = strings.TrimRight(ctoGoString(&cUserLicenses[0], bufferSizeMax), "\x00")
   if userLicensesJson != "" {
      licenses := []byte(userLicensesJson)
      json.Unmarshal(licenses, userLicenses)
   }
   return int(status)
}

// GetLicenseType gets the license type (node-locked or hosted-floating).
//
// Parameters:
//   - licenseType: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE
func GetLicenseType(licenseType *string) int {
	var cLicenseType = getCArray(bufferSize256)
	status := C.GetLicenseType(&cLicenseType[0], bufferSize256)
	*licenseType = ctoGoString(&cLicenseType[0], bufferSize256)
	return int(status)
}

// GetActivationId gets the activation id.
//
// Parameters:
//   - id: pointer to a buffer that receives the value of the string
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE
func GetActivationId(id *string) int {
   var cActivationId = getCArray(bufferSize256)
   status := C.GetActivationId(&cActivationId[0], bufferSize256)
   *id = ctoGoString(&cActivationId[0], bufferSize256)
   return int(status)
}

// GetActivationMetadata gets the activation metadata.
//
// Parameters:
//   - key: metadata key to retrieve the value
//   - value: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_METADATA_KEY_NOT_FOUND, LA_E_BUFFER_SIZE
func GetActivationMetadata(key string, value *string) int {
	cKey := goToCString(key)
	var cValue = getCArray(bufferSize4096)
	status := C.GetActivationMetadata(cKey, &cValue[0], bufferSize4096)
	*value = ctoGoString(&cValue[0], bufferSize4096)
	freeCString(cKey)
	return int(status)
}

// GetActivationMode gets the mode of activation (online or offline).
//
// Parameters:
//   - initialMode: pointer to a buffer that receives the initial mode of activation
//   - currentMode: pointer to a buffer that receives the current mode of activation
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE
func GetActivationMode(initialMode *string, currentMode *string) int {
   var cInitialMode = getCArray(bufferSize256)
   var cCurrentMode = getCArray(bufferSize256)
   status := C.GetActivationMode(&cInitialMode[0], bufferSize256, &cCurrentMode[0], bufferSize256)
   *initialMode = ctoGoString(&cInitialMode[0], bufferSize256)
   *currentMode = ctoGoString(&cCurrentMode[0], bufferSize256)
   return int(status)
}

// GetActivationMeterAttributeUses gets the meter attribute uses consumed by the activation.
//
// Parameters:
//   - name: name of the meter attribute
//   - uses: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_METER_ATTRIBUTE_NOT_FOUND
func GetActivationMeterAttributeUses(name string, uses *uint) int {
	cName := goToCString(name)
	var cUses C.uint
	status := C.GetActivationMeterAttributeUses(cName, &cUses)
	*uses = uint(cUses)
	freeCString(cName)
	return int(status)
}

// GetServerSyncGracePeriodExpiryDate gets the server sync grace period expiry date timestamp.
//
// Parameters:
//   - expiryDate: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED
func GetServerSyncGracePeriodExpiryDate(expiryDate *uint) int {
	var cExpiryDate C.uint
	status := C.GetServerSyncGracePeriodExpiryDate(&cExpiryDate)
	*expiryDate = uint(cExpiryDate)
	return int(status)
}

// GetLastActivationError Gets the error code that caused the activation data to be cleared.

// Parameters:
// 	- errorCode: pointer to the integer that receives the value

// Return codes:
//
//	LA_OK, LA_E_PRODUCT_ID
func GetLastActivationError(errorCode *uint) int {
	var cErrorCode C.uint
	status := C.GetLastActivationError(&cErrorCode)
	*errorCode = uint(cErrorCode)
	return int(status)
}

// GetTrialActivationMetadata gets the trial activation metadata.
//
// Parameters:
//   - key: metadata key to retrieve the value
//   - value: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_METADATA_KEY_NOT_FOUND, LA_E_BUFFER_SIZE
func GetTrialActivationMetadata(key string, value *string) int {
	cKey := goToCString(key)
	var cValue = getCArray(bufferSize4096)
	status := C.GetTrialActivationMetadata(cKey, &cValue[0], bufferSize4096)
	*value = ctoGoString(&cValue[0], bufferSize4096)
	freeCString(cKey)
	return int(status)
}

// GetCustomAttribute gets the value of the custom attribute for the specified resource type.
//
// Only the custom attributes which grant the application read access are available. An
// attribute whose application access is set to none behaves as if it does not exist and
// returns LA_E_CUSTOM_ATTRIBUTE_NOT_FOUND.
//
// A value set with SetCustomAttribute() is not returned by this function until the license
// or trial has been activated or synced.
//
// Parameters:
//   - resourceType: the resource on which the custom attribute is defined. Pass exactly one of the
//     following values: LA_RESOURCE_TYPE_PRODUCT, LA_RESOURCE_TYPE_LICENSE,
//     LA_RESOURCE_TYPE_USER, LA_RESOURCE_TYPE_ACTIVATION, LA_RESOURCE_TYPE_TRIAL_ACTIVATION,
//     LA_RESOURCE_TYPE_ORGANIZATION. Combining the values using the bitwise OR operator is
//     not supported.
//
//     LA_RESOURCE_TYPE_PRODUCT: Gets the custom attribute defined on the product. This is
//     available for trial as well as license activations.
//
//     LA_RESOURCE_TYPE_LICENSE: Gets the custom attribute defined on the license.
//
//     LA_RESOURCE_TYPE_USER: Gets the custom attribute defined on the user the license is
//     assigned to.
//
//     LA_RESOURCE_TYPE_ACTIVATION: Gets the custom attribute defined on the current activation.
//
//     LA_RESOURCE_TYPE_TRIAL_ACTIVATION: Gets the custom attribute defined on the current
//     trial activation.
//
//     LA_RESOURCE_TYPE_ORGANIZATION: Gets the custom attribute defined on the organization
//     the license is linked to.
//
//   - name: name of the custom attribute to retrieve the value.
//   - value: pointer to a string that receives the value.
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_CUSTOM_ATTRIBUTE_RESOURCE_TYPE_INVALID,
//   LA_E_CUSTOM_ATTRIBUTE_NOT_FOUND, LA_E_BUFFER_SIZE
func GetCustomAttribute(resourceType uint, name string, value *string) int {
	cResourceType := (C.uint)(resourceType)
	cName := goToCString(name)
	var cValue = getCArray(bufferSize4096)
	status := C.GetCustomAttribute(cResourceType, cName, &cValue[0], bufferSize4096)
	*value = strings.TrimRight(ctoGoString(&cValue[0], bufferSize4096), "\x00")
	freeCString(cName)
	return int(status)
}

// GetCustomAttributes gets the custom attributes for the specified resource type.
//
// Only the custom attributes which grant the application read access are returned.
//
// Parameters:
//   - resourceType: the resource on which the custom attributes are defined. Pass exactly one of the
//     following values: LA_RESOURCE_TYPE_PRODUCT, LA_RESOURCE_TYPE_LICENSE,
//     LA_RESOURCE_TYPE_USER, LA_RESOURCE_TYPE_ACTIVATION, LA_RESOURCE_TYPE_TRIAL_ACTIVATION,
//     LA_RESOURCE_TYPE_ORGANIZATION. Combining the values using the bitwise OR operator is
//     not supported.
//   - customAttributes: pointer to an array of CustomAttribute structs that receives the values.
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_CUSTOM_ATTRIBUTE_RESOURCE_TYPE_INVALID, LA_E_BUFFER_SIZE
func GetCustomAttributes(resourceType uint, customAttributes *[]CustomAttribute) int {
	cResourceType := (C.uint)(resourceType)
	var cCustomAttributes = getCArray(bufferSize262144)
	status := C.GetCustomAttributesInternal(cResourceType, &cCustomAttributes[0], bufferSize262144)
	customAttributesJson := strings.TrimRight(ctoGoString(&cCustomAttributes[0], bufferSize262144), "\x00")
	if customAttributesJson != "" {
		attributes := []byte(customAttributesJson)
		json.Unmarshal(attributes, customAttributes)
	}
	return int(status)
}

// GetTrialExpiryDate gets the trial expiry date timestamp.
//
// Parameters:
//   - trialExpiryDate: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED
func GetTrialExpiryDate(trialExpiryDate *uint) int {
	var cTrialExpiryDate C.uint
	status := C.GetTrialExpiryDate(&cTrialExpiryDate)
	*trialExpiryDate = uint(cTrialExpiryDate)
	return int(status)
}

// GetTrialId gets the trial activation id. Used in case of trial extension.
//
// Parameters:
//   - trialId: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED, LA_E_BUFFER_SIZE
func GetTrialId(trialId *string) int {
	var cTrialId = getCArray(bufferSize256)
	status := C.GetTrialId(&cTrialId[0], bufferSize256)
	*trialId = ctoGoString(&cTrialId[0], bufferSize256)
	return int(status)
}

// GetLocalTrialExpiryDate gets the trial expiry date timestamp.
//
// Parameters:
//   - trialExpiryDate: pointer to the integer that receives the value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME_MODIFIED
func GetLocalTrialExpiryDate(trialExpiryDate *uint) int {
	var cTrialExpiryDate C.uint
	status := C.GetLocalTrialExpiryDate(&cTrialExpiryDate)
	*trialExpiryDate = uint(cTrialExpiryDate)
	return int(status)
}

// GetLibraryVersion gets the version of this library.
//
// Parameters:
//   - libraryVersion: pointer to a string that receives the value
//
// Return codes:
//   LA_OK, LA_E_BUFFER_SIZE
func GetLibraryVersion(libraryVersion *string) int {
	var cLibraryVersion = getCArray(bufferSize256)
	status := C.GetLibraryVersion(&cLibraryVersion[0], bufferSize256)
	*libraryVersion = ctoGoString(&cLibraryVersion[0], bufferSize256)
	return int(status)
}

// GetDataStoreInfo gets information about the data store used by LexActivator on
// the current platform, including the location where the data is stored.
//
// The path is the fully resolved location of the data and does not include the
// name of the data file. If a custom directory has been set using the
// SetDataDirectory() function, that directory is returned.
//
// On Windows, when the LA_USER or LA_SYSTEM flag is used, the data is stored in
// the registry. In that case the path is the registry key path and not a
// filesystem directory.
//
// When the LA_IN_MEMORY flag is used, nothing is persisted, StorageKind is
// "in-memory" and Path is empty.
//
// This function must be called after calling the SetProductId() function.
//
// Parameters:
//   - dataStoreInfo: pointer to the DataStoreInfo struct that receives the information.
//
// Return codes:
//
//	LA_OK, LA_E_PRODUCT_ID, LA_E_BUFFER_SIZE
//
// Note: The path is intended for inspection only. Do not delete, move or modify
// its contents. To release the activation and clear the activation data of your
// product, use the DeactivateLicense() function.
func GetDataStoreInfo(dataStoreInfo *DataStoreInfo) int {
	var cDataStoreInfo = getCArray(bufferSize2048)
	status := C.GetDataStoreInfoInternal(&cDataStoreInfo[0], bufferSize2048)
	dataStoreInfoJson := strings.TrimRight(ctoGoString(&cDataStoreInfo[0], bufferSize2048), "\x00")
	if dataStoreInfoJson != "" {
		dataStore := []byte(dataStoreInfoJson)
		json.Unmarshal(dataStore, dataStoreInfo)
	}
	return int(status)
}

// CheckForReleaseUpdate checks whether a new release is available for the product.
//
// This function should only be used if you manage your releases through
// Cryptlex release management API.
//
// Deprecated: This function is deprecated. Use CheckReleaseUpdate() instead.
//
// Parameters:
//   - platform: release platform e.g. windows, macos, linux
//   - version: current release version
//   - channel: release channel e.g. stable
//   - releaseUpdateCallback: name of the callback function.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_RELEASE_VERSION_FORMAT
func CheckForReleaseUpdate(platform string, version string, channel string, callbackFunction func(int)) int {
	cPlatform := goToCString(platform)
	cVersion := goToCString(version)
	cChannel := goToCString(channel)
	status := C.CheckForReleaseUpdate(cPlatform, cVersion, cChannel, (C.CallbackType)(unsafe.Pointer(C.releaseUpdateCallbackCgoGateway)))
	legacyReleaseCallbackFunction = callbackFunction
	freeCString(cPlatform)
	freeCString(cVersion)
	freeCString(cChannel)
	return int(status)
}

// CheckReleaseUpdate checks whether a new release is available for the product.
//
// This function should only be used if you manage your releases through
// Cryptlex release management API.
//
// When this function is called the release update callback function gets invoked
// which passes the following parameters:
//
// * status - determines if any update is available or not. It also determines whether
//   an update is allowed or not. Expected values are LA_RELEASE_UPDATE_AVAILABLE,
//   LA_RELEASE_UPDATE_NOT_AVAILABLE, LA_RELEASE_UPDATE_AVAILABLE_NOT_ALLOWED.
//
// * release - returns release struct of the latest available release, depending on the
//   flag LA_RELEASES_ALLOWED or LA_RELEASES_ALL passed to the CheckReleaseUpdate().
//
// * userData - data that is passed to the callback function when it is registered
//   using the CheckReleaseUpdate function. This parameter is optional and can be nil if no user data
//   is passed to the CheckReleaseUpdate function.
//
// Parameters:
//   - releaseUpdateCallback: name of the callback function.
//   - releaseFlags: if an update only related to the allowed release is required, 
//     then use LA_RELEASES_ALLOWED. Otherwise, if an update for all the releases is
//     required, then use LA_RELEASES_ALL.
//   - userData: data that can be passed to the callback function. This parameter has
//     to be nil if no user data needs to be passed to the callback.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_RELEASE_VERSION_FORMAT, LA_E_RELEASE_VERSION, LA_E_RELEASE_PLATFORM, LA_E_RELEASE_CHANNEL
func CheckReleaseUpdate(releaseUpdateCallbackFunction func(int, *Release, interface{}), releaseFlags uint, userData interface{}) int {
   cReleaseFlags := (C.uint)(releaseFlags)
	status := C.CheckReleaseUpdateInternal((C.ReleaseCallbackTypeInternal)(unsafe.Pointer(C.newReleaseUpdateCallbackCgoGateway)), cReleaseFlags, nil)
	releaseCallbackFunction = releaseUpdateCallbackFunction
   releaseCallbackFunctionUserData = userData
	return int(status)
}

// AuthenticateUser It sends the request to the Cryptlex servers to authenticate the user.
//
// Parameters:
//   - email: user email address.
//   - password: user password.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_INET, LA_E_SERVER, LA_E_RATE_LIMIT, LA_E_AUTHENTICATION_FAILED
func AuthenticateUser(email string, password string) int {
   cEmail := goToCString(email)
	cPassword := goToCString(password)
   status := C.AuthenticateUser(cEmail, cPassword)
   freeCString(cEmail)
	freeCString(cPassword)
   return int(status)
}

// AuthenticateUserWithIdToken authenticates the user via OIDC Id token.
//
// Parameters:
//   - idToken: The id token obtained from the OIDC provider.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID, LA_E_INET, LA_E_SERVER, LA_E_RATE_LIMIT, LA_E_AUTHENTICATION_ID_TOKEN_INVALID, LA_E_OIDC_SSO_NOT_ENABLED, LA_E_USERS_LIMIT_REACHED
func AuthenticateUserWithIdToken(idToken string) int {
   cIdToken := goToCString(idToken)
   status := C.AuthenticateUserWithIdToken(cIdToken)
   freeCString(cIdToken)
   return int(status)
}

// LookupLicense retrieves the license information from the Cryptlex servers
// without activating the license.
//
// This function sends a network request to the Cryptlex servers. It is optional
// and is not required by the standard activation flow. It is intended for
// applications that need license information before activation, e.g. the license
// type.
//
// This function must be called after SetProductData(). It does not require
// SetProductId() to be called first.
//
// Parameters:
//   - licenseKey: the license key to look up.
//   - licenseLookupInfo: pointer to the LicenseLookupInfo struct that receives the license information.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_DATA, LA_E_LICENSE_KEY, LA_E_INET, LA_E_SERVER, LA_E_CLIENT, LA_E_RATE_LIMIT, LA_E_BUFFER_SIZE
//
// Note: This function neither validates the license nor stores anything on the
// device, and it has no effect on the activation state of the application. Use
// ActivateLicense() to activate the license.
func LookupLicense(licenseKey string, licenseLookupInfo *LicenseLookupInfo) int {
   cLicenseKey := goToCString(licenseKey)
   var cLicenseLookupInfo = getCArray(bufferSize1024)
   status := C.LookupLicenseInternal(cLicenseKey, &cLicenseLookupInfo[0], bufferSize1024)
   freeCString(cLicenseKey)
   licenseLookupInfoJson := strings.TrimRight(ctoGoString(&cLicenseLookupInfo[0], bufferSize1024), "\x00")
   if licenseLookupInfoJson != "" {
      json.Unmarshal([]byte(licenseLookupInfoJson), licenseLookupInfo)
   }
   return int(status)
}

// ActivateLicense activates the license by contacting the Cryptlex servers. It
// validates the key and returns with encrypted and digitally signed token
// which it stores and uses to activate your application.
//
// This function should be executed at the time of registration, ideally on
// a button click.
//
// Return codes:
//   LA_OK, LA_EXPIRED, LA_SUSPENDED, LA_E_REVOKED, LA_FAIL, LA_E_PRODUCT_ID, LA_E_INET, LA_E_VM, LA_E_TIME, LA_E_ACTIVATION_LIMIT, LA_E_SERVER, LA_E_CLIENT, LA_E_AUTHENTICATION_FAILED, LA_E_LICENSE_TYPE, LA_E_COUNTRY, LA_E_IP, LA_E_RATE_LIMIT, LA_E_LICENSE_KEY, LA_E_RELEASE_VERSION_NOT_ALLOWED, LA_E_RELEASE_VERSION_FORMAT, LA_E_CUSTOM_ATTRIBUTE_INVALID
func ActivateLicense() int {
	status := C.ActivateLicense()
	return int(status)
}

// ActivateLicenseOffline activates your licenses using the offline activation response file.
//
// Parameters:
//   - filePath: path of the offline activation response file.
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_FILE_PERMISSION, LA_E_OFFLINE_RESPONSE_FILE, LA_E_VM, LA_E_TIME, LA_E_FILE_PATH, LA_E_OFFLINE_RESPONSE_FILE_EXPIRED
func ActivateLicenseOffline(filePath string) int {
	cFilePath := goToCString(filePath)
	status := C.ActivateLicenseOffline(cFilePath)
	freeCString(cFilePath)
	return int(status)
}

// GenerateOfflineActivationRequest generates the offline activation request needed for generating
// offline activation response in the dashboard.
//
// Parameters:
//   - filePath: path of the file for the offline request.
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_FILE_PERMISSION
func GenerateOfflineActivationRequest(filePath string) int {
	cFilePath := goToCString(filePath)
	status := C.GenerateOfflineActivationRequest(cFilePath)
	freeCString(cFilePath)
	return int(status)
}

// DeactivateLicense deactivates the license activation and frees up the corresponding activation
// slot by contacting the Cryptlex servers.
//
// This function should be executed at the time of de-registration, ideally on
// a button click.
//
// Return codes:
//   LA_OK, LA_E_DEACTIVATION_LIMIT, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_LICENSE_KEY, LA_E_INET, LA_E_SERVER, LA_E_RATE_LIMIT, LA_E_TIME_MODIFIED
func DeactivateLicense() int {
	status := C.DeactivateLicense()
	return int(status)
}

// GenerateOfflineDeactivationRequest generates the offline deactivation request needed for deactivation of
// the license in the dashboard and deactivates the license locally.
//
// A valid offline deactivation file confirms that the license has been successfully
// deactivated on the user's machine.
//
// Parameters:
//   - filePath: path of the file for the offline request.
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_FILE_PERMISSION, LA_E_INET, LA_E_TIME_MODIFIED
func GenerateOfflineDeactivationRequest(filePath string) int {
	cFilePath := goToCString(filePath)
	status := C.GenerateOfflineDeactivationRequest(cFilePath)
	freeCString(cFilePath)
	return int(status)
}

// IsLicenseGenuine verifies whether your app is genuinely activated or not. The verification is
// done locally by verifying the cryptographic digital signature fetched at the time of
// activation.
//
// After verifying locally, it schedules a server check in a separate thread. After the
// first server sync it periodically does further syncs at a frequency set for the license.
//
// In case server sync fails due to network error, and it continues to fail for fixed
// number of days (grace period), the function returns LA_GRACE_PERIOD_OVER instead of LA_OK.
//
// This function must be called on every start of your program to verify the activation
// of your app.
//
// Return codes:
//   LA_OK, LA_EXPIRED, LA_SUSPENDED, LA_GRACE_PERIOD_OVER, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_TIME, LA_E_TIME_MODIFIED

//NOTE: If application was activated offline using ActivateLicenseOffline() function, you
//may want to set grace period to 0 to ignore grace period.
func IsLicenseGenuine() int {
	status := C.IsLicenseGenuine()
	return int(status)
}

// IsLicenseValid verifies whether your app is genuinely activated or not. The verification is
// done locally by verifying the cryptographic digital signature fetched at the time of
// activation.
//
// This is just an auxiliary function which you may use in some specific cases, when you
// want to skip the server sync.
//
// Return codes:
//   LA_OK, LA_EXPIRED, LA_SUSPENDED, LA_GRACE_PERIOD_OVER, LA_FAIL, LA_E_PRODUCT_ID, LA_E_LICENSE_KEY, LA_E_TIME, LA_E_TIME_MODIFIED
// NOTE: You may want to set grace period to 0 to ignore grace period.
func IsLicenseValid() int {
	status := C.IsLicenseValid()
	return int(status)
}

// SyncLicenseActivation synchronizes the activation data with the Cryptlex servers.
//
// The license must already be activated when this function is called.
//
// This is a blocking call that performs a one-time synchronization to refresh the local
// license data.
//
// In most cases, rely on IsLicenseGenuine(), which automatically handles periodic background
// synchronization based on the configured interval.
//
// Return codes:
//   LA_OK, LA_EXPIRED, LA_SUSPENDED, LA_E_REVOKED, LA_FAIL, LA_E_PRODUCT_ID, LA_E_INET, LA_E_VM,
// 	 LA_E_TIME, LA_E_ACTIVATION_LIMIT, LA_E_FREE_PLAN_ACTIVATION_LIMIT_REACHED, LA_E_SERVER,
// 	 LA_E_CLIENT, LA_E_TIME_MODIFIED, LA_E_AUTHENTICATION_FAILED, LA_E_LICENSE_TYPE, LA_E_COUNTRY,
// 	 LA_E_IP, LA_E_RATE_LIMIT, LA_E_LICENSE_KEY, LA_E_RELEASE_VERSION_NOT_ALLOWED,
// 	 LA_E_RELEASE_VERSION_FORMAT, LA_E_LICENSE_NOT_EFFECTIVE
//
// NOTE: Do not use this function in regular application flow. Use it only when an immediate
// synchronization is required.
func SyncLicenseActivation() int {
	status := C.SyncLicenseActivation()
	return int(status)
}

// ActivateTrial starts the verified trial in your application by contacting the Cryptlex servers.
//
// This function should be executed when your application starts first time on
// the user's computer, ideally on a button click.
//
// Return codes:
//   LA_OK, LA_TRIAL_EXPIRED, LA_FAIL, LA_E_PRODUCT_ID, LA_E_INET, LA_E_VM, LA_E_TIME, LA_E_SERVER, LA_E_CLIENT, LA_E_COUNTRY, LA_E_IP, LA_E_RATE_LIMIT, LA_E_CUSTOM_ATTRIBUTE_INVALID
func ActivateTrial() int {
	status := C.ActivateTrial()
	return int(status)
}

// SyncTrialActivation synchronizes the trial activation data with the Cryptlex servers.
//
// The trial must already be activated when this function is called.
//
// This is a blocking call that performs a one-time synchronization to refresh the local trial
// data.
//
// Unlike IsTrialGenuine(), which validates the trial activation data locally, this function
// performs an immediate synchronization with the servers.
//
// Return codes:
//   LA_OK, LA_TRIAL_EXPIRED, LA_FAIL, LA_E_PRODUCT_ID, LA_E_INET, LA_E_VM, LA_E_TIME,
// 	 LA_E_SERVER, LA_E_CLIENT, LA_E_COUNTRY, LA_E_IP, LA_E_RATE_LIMIT, LA_E_TIME_MODIFIED,
//   LA_E_CONTAINER
//
// NOTE: Use this function to immediately reflect server-side changes on the user's machine,
// such as trial extensions.
func SyncTrialActivation() int {
	status := C.SyncTrialActivation()
	return int(status)
}

// ActivateTrialOffline activates the trial using the offline activation response file.
//
// Parameters:
//   - filePath: path of the offline activation response file.
//
// Return codes:
//   LA_OK, LA_TRIAL_EXPIRED, LA_FAIL, LA_E_PRODUCT_ID, LA_E_OFFLINE_RESPONSE_FILE, LA_E_VM, LA_E_TIME, LA_E_FILE_PATH, LA_E_OFFLINE_RESPONSE_FILE_EXPIRED
func ActivateTrialOffline(filePath string) int {
	cFilePath := goToCString(filePath)
	status := C.ActivateTrialOffline(cFilePath)
	freeCString(cFilePath)
	return int(status)
}

// GenerateOfflineTrialActivationRequest generates the offline trial activation request needed for generating
// offline trial activation response in the dashboard.
//
// Parameters:
//   - filePath: path of the file for the offline request.
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_FILE_PERMISSION
func GenerateOfflineTrialActivationRequest(filePath string) int {
	cFilePath := goToCString(filePath)
	status := C.GenerateOfflineTrialActivationRequest(cFilePath)
	freeCString(cFilePath)
	return int(status)
}

// IsTrialGenuine verifies whether trial has started and is genuine or not. The
// verification is done locally by verifying the cryptographic digital signature
// fetched at the time of trial activation.
//
// This function must be called on every start of your program during the trial period.
//
// Return codes:
//   LA_OK, LA_TRIAL_EXPIRED, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME, LA_E_TIME_MODIFIED
func IsTrialGenuine() int {
	status := C.IsTrialGenuine()
	return int(status)
}

// ActivateLocalTrial starts the local(unverified) trial.
//
// This function should be executed when your application starts first time on
// the user's computer.
//
// Parameters:
//   - trialLength: trial length in days
//
// Return codes:
//   LA_OK, LA_LOCAL_TRIAL_EXPIRED, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME_MODIFIED
//
// Note: The function is only meant for local(unverified) trials.
func ActivateLocalTrial(trialLength uint) int {
	cTrialLength := (C.uint)(trialLength)
	status := C.ActivateLocalTrial(cTrialLength)
	return int(status)
}

// IsLocalTrialGenuine It verifies whether trial has started and is genuine or not. The
//  verification is done locally.
//
// This function must be called on every start of your program during the trial period.
//
// Return codes:
//   LA_OK, LA_LOCAL_TRIAL_EXPIRED, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME_MODIFIED
func IsLocalTrialGenuine() int {
	status := C.IsLocalTrialGenuine()
	return int(status)
}

// ExtendLocalTrial extends the local trial.
//
// Parameters:
//   - trialExtensionLength: number of days to extend the trial
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_TIME_MODIFIED
//
// Note: The function is only meant for local(unverified) trials.
func ExtendLocalTrial(trialExtensionLength uint) int {
	cTrialExtensionLength := (C.uint)(trialExtensionLength)
	status := C.ExtendLocalTrial(cTrialExtensionLength)
	return int(status)
}

// IncrementActivationMeterAttributeUses increments the meter attribute uses of the activation.
//
// Parameters:
//   - name: name of the meter attribute
//   - increment: the increment value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_METER_ATTRIBUTE_NOT_FOUND, LA_E_INET, LA_E_TIME, LA_E_SERVER, LA_E_CLIENT, LA_E_METER_ATTRIBUTE_USES_LIMIT_REACHED, LA_E_AUTHENTICATION_FAILED, LA_E_COUNTRY, LA_E_IP, LA_E_RATE_LIMIT, LA_E_LICENSE_KEY
func IncrementActivationMeterAttributeUses(name string, increment uint) int {
	cName := goToCString(name)
	cIncrement := (C.uint)(increment)
	status := C.IncrementActivationMeterAttributeUses(cName, cIncrement)
	freeCString(cName)
	return int(status)
}

// DecrementActivationMeterAttributeUses decrements the meter attribute uses of the activation.
//
// Parameters:
//   - name: name of the meter attribute
//   - decrement: the decrement value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_METER_ATTRIBUTE_NOT_FOUND, LA_E_INET, LA_E_TIME, LA_E_SERVER, LA_E_CLIENT, LA_E_RATE_LIMIT, LA_E_LICENSE_KEY, LA_E_AUTHENTICATION_FAILED, LA_E_COUNTRY, LA_E_IP, LA_E_ACTIVATION_NOT_FOUND

//NOTE: If the decrement is more than the current uses, it resets the uses to 0.

func DecrementActivationMeterAttributeUses(name string, decrement uint) int {
	cName := goToCString(name)
	cDecrement := (C.uint)(decrement)
	status := C.DecrementActivationMeterAttributeUses(cName, cDecrement)
	freeCString(cName)
	return int(status)
}

// ResetActivationMeterAttributeUses resets the meter attribute uses consumed by the activation.
//
// Parameters:
//   - name: name of the meter attribute
//   - decrement: the decrement value
//
// Return codes:
//   LA_OK, LA_FAIL, LA_E_PRODUCT_ID, LA_E_METER_ATTRIBUTE_NOT_FOUND, LA_E_INET, LA_E_TIME, LA_E_SERVER, LA_E_CLIENT, LA_E_RATE_LIMIT, LA_E_LICENSE_KEY, LA_E_AUTHENTICATION_FAILED, LA_E_COUNTRY, LA_E_IP, LA_E_ACTIVATION_NOT_FOUND
func ResetActivationMeterAttributeUses(name string) int {
	cName := goToCString(name)
	status := C.ResetActivationMeterAttributeUses(cName)
	freeCString(cName)
	return int(status)
}

// MigrateToSystemWideActivation migrates existing license data to system-wide storage.
//
// Call this function after SetProductData().
//
// If you intend to use a custom data directory after migration, set it first using SetDataDirectory().
//
// Parameters:
//
//   - oldPermissionFlag: permission flag used previously
//
// Return Codes:
//
//	LA_OK, LA_E_FILE_PERMISSION, LA_E_PRODUCT_DATA, LA_E_INVALID_PERMISSION_FLAG, LA_E_SYSTEM_PERMISSION, LA_FAIL
//
// NOTE: The function does not support migration from custom data directories.
func MigrateToSystemWideActivation(oldPermissionFlag uint) int {
	cOldPermissionFlag := (C.uint)(oldPermissionFlag)
	status := C.MigrateToSystemWideActivation(cOldPermissionFlag)
	return int(status)
}

// Reset resets the activation and trial data stored in the machine.
//
// This function is meant for developer testing only.
//
// Return codes:
//   LA_OK, LA_E_PRODUCT_ID
//
// Note: The function does not reset local(unverified) trial data.
func Reset() int {
	status := C.Reset()
	return int(status)
}
