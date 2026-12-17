package uuid

// StampVersionVariant stamps the version and variant of the UUID.
func StampVersionVariant(uuid UUID, version Version, variant Variant) UUID {
	stampVersionVariantOn(&uuid, version, variant)

	return uuid
}

// StampVersion stamps the version and variant of the UUID.
func stampVersionVariantOn(uuid *UUID, version Version, variant Variant) {
	uuid.setVersion(version)
	uuid.setVariant(variant)
}

// batchStampVersionVariant stamps the version and variant of the UUIDs.
func batchStampVersionVariant(uuids []UUID, version Version, variant Variant) []UUID {
	for i := range uuids {
		uuids[i].setVersion(version)
		uuids[i].setVariant(variant)
	}

	return uuids
}
