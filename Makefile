.DEFAULT: all

# Makefile targets:
#
# all:
#    Build the necessary results tree under bin/
#    Build all main golang programs
#
# yaml:
#    Build the 'all' target
#    Build bitsavers & vaxhaven YAML output
#
BIN_DIR = bin

define go_build
$(BIN_DIR)/$(1): $(wildcard $(1)/*.go)
	go build -o $$@ ./$(1)

endef

GO_PROGRAMS += bitsavers-to-yaml
GO_PROGRAMS += file-tree-to-yaml
GO_PROGRAMS += find-locally-unique
GO_PROGRAMS += local-archive-to-yaml
GO_PROGRAMS += manx-to-yaml
GO_PROGRAMS += vaxhaven-to-yaml
GO_PROGRAMS += yaml-to-csv

YAML_OUTPUT += $(BIN_DIR)/yaml/bitsavers.yaml
YAML_OUTPUT += $(BIN_DIR)/yaml/local-archive.yaml
YAML_OUTPUT += $(BIN_DIR)/yaml/manx.yaml
YAML_OUTPUT += $(BIN_DIR)/yaml/vaxhaven.yaml


.PHONY: build.tree

build.tree:
	@mkdir -p $(BIN_DIR)
	@mkdir -p $(BIN_DIR)/yaml

all: build.tree

all: $(foreach PRG,$(GO_PROGRAMS),$(BIN_DIR)/$(PRG))

all: $(eval $(foreach PRG,$(GO_PROGRAMS),$(call go_build,$(PRG))))

all: ${YAML_OUTPUT}

all: $(BIN_DIR)/all-docs.csv

all: $(BIN_DIR)/locally-unique.yaml

$(BIN_DIR)/all-docs.csv: $(BIN_DIR)/yaml-to-csv ${YAML_OUTPUT}
	$(BIN_DIR)/yaml-to-csv --csv $@ ${YAML_OUTPUT}

$(BIN_DIR)/yaml/bitsavers.yaml: $(BIN_DIR)/bitsavers-to-yaml data/bitsavers-IndexByDate.txt
	$(BIN_DIR)/bitsavers-to-yaml --yaml-output $@

$(BIN_DIR)/yaml/vaxhaven.yaml: $(BIN_DIR)/vaxhaven-to-yaml data/VaxHaven.txt
	$(BIN_DIR)/vaxhaven-to-yaml  --yaml-output $@

$(BIN_DIR)/yaml/manx.yaml: $(BIN_DIR)/manx-to-yaml data/manx-mysql-dump-20100609-COPY data/manx-mysql-dump-20100609-PUB data/manx-mysql-dump-20100609-PUB_HISTORY
	$(BIN_DIR)/manx-to-yaml  --yaml-output $@

$(BIN_DIR)/yaml/local-archive.yaml: $(BIN_DIR)/local-archive-to-yaml data/indirect.root.txt
	$(BIN_DIR)/local-archive-to-yaml --md5-cache cache/md5.store  --md5-sum --indirect-file data/indirect.root.txt --yaml-output $@

$(BIN_DIR)/locally-unique.yaml: $(BIN_DIR)/find-locally-unique $(BIN_DIR)/yaml/local-archive.yaml $(BIN_DIR)/yaml/bitsavers.yaml $(BIN_DIR)/yaml/vaxhaven.yaml $(BIN_DIR)/yaml/manx.yaml
	$(BIN_DIR)/find-locally-unique \
		--local $(BIN_DIR)/yaml/local-archive.yaml \
		--remote $(BIN_DIR)/yaml/bitsavers.yaml \
		--remote $(BIN_DIR)/yaml/vaxhaven.yaml \
		--remote $(BIN_DIR)/yaml/manx.yaml \
		--matching-strictness normal \
		--yaml $@
