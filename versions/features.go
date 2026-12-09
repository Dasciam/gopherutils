package versions

const (
	// MaceImplemented is the protocol version where the Mace item was introduced (1.21.0).
	MaceImplemented = Protocol1_21_0
	// SpearImplemented is the protocol version where the Spear item was introduced (1.21.130).
	SpearImplemented = Protocol1_21_130
	// ClientDamageTiltConfiguringImplemented is the protocol version where the client can configure
	// damage tilt strength in client settings (1.21.130).
	ClientDamageTiltConfiguringImplemented = Protocol1_21_130
	// DebugShapeEntityLinkingImplemented is the protocol version where the server can link debug shapes
	// to entities (1.26.0).
	DebugShapeEntityLinkingImplemented = Protocol1_26_0
	// JWTDiscontinued is the protocol version where the old JWT authentication method has
	// discontinued. (1.26.10)
	JWTDiscontinued = Protocol1_26_10
	// DebugShapeEntityLinkOriginChanged is the protocol version where the origin of debug shape
	// entity linking was changed (1.26.10).
	DebugShapeEntityLinkOriginChanged = Protocol1_26_10
	// CustomDimensionsImplemented is the protocol version where custom dimensions were introduced (1.26.20).
	CustomDimensionsImplemented = Protocol1_26_20
	// NetherNetSupportImplemented is the protocol version where connecting to servers using the NetherNet
	// protocol through "Servers" tab was implemented (1.26.40)
	NetherNetSupportImplemented = Protocol1_26_40
	// DataDrivenVanillaBlocksMandatory is the protocol version where data-driven vanilla blocks are necessary to
	// not break the vanilla block palette.
	DataDrivenVanillaBlocksMandatory = Protocol1_26_50
	// RakNetDiscontinued is the protocol version where the client can't connect to the server by using the RakNet protocol.
	RakNetDiscontinued = Protocol1_26_60
	// OffHandJavaParityImplemented is the protocool version where the client can almost fully use the off-hand like in Java
	// Edition.
	OffHandJavaParityImplemented = Protocol1_26_70
)

// featureMap maps feature string IDs to their implementation protocol version.
var featureMap = map[string]int32{}

// RegisterFeature adds a feature to the registry with a string ID.
// Not thread safe, should run during initialisation.
func RegisterFeature(id string, protocol int32) {
	featureMap[id] = protocol
}

// FeatureByID returns the protocol version where a feature was implemented.
func FeatureByID(id string) (int32, bool) {
	protocol, ok := featureMap[id]
	return protocol, ok
}

// HasFeatureByID returns true if the given protocol version supports the feature with the specified ID.
func HasFeatureByID(protocol int32, id string) bool {
	feature, ok := FeatureByID(id)
	if !ok {
		return false
	}
	return protocol >= feature
}

// HasFeature returns true if the given protocol version supports the specified feature.
func HasFeature(protocol, feature int32) bool {
	return protocol >= feature
}

func init() {
	RegisterFeature("mace_implemented", MaceImplemented)
	RegisterFeature("spear_implemented", SpearImplemented)
	RegisterFeature("client_damage_tilt_configuring_implemented", ClientDamageTiltConfiguringImplemented)
	RegisterFeature("debug_shape_entity_linking_implemented", DebugShapeEntityLinkingImplemented)
	RegisterFeature("jwt_discontinued", JWTDiscontinued)
	RegisterFeature("debug_shape_entity_link_origin_changed", DebugShapeEntityLinkOriginChanged)
	RegisterFeature("custom_dimensions_implemented", CustomDimensionsImplemented)
	RegisterFeature("nethernet_support_implemented", NetherNetSupportImplemented)
	RegisterFeature("data_driven_vanilla_blocks_mandatory", DataDrivenVanillaBlocksMandatory)
	RegisterFeature("raknet_discontinued", RakNetDiscontinued)
	RegisterFeature("offhand_java_parity_implemented", OffHandJavaParityImplemented)
}
