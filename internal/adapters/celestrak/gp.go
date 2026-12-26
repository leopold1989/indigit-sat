// Package celestrak 读取单个公开 GP 记录，不传播轨道，不写入方案。
package celestrak

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxBytes = 16 << 10
	header   = "OBJECT_NAME,OBJECT_ID,EPOCH,MEAN_MOTION,ECCENTRICITY,INCLINATION,RA_OF_ASC_NODE,ARG_OF_PERICENTER,MEAN_ANOMALY,EPHEMERIS_TYPE,CLASSIFICATION_TYPE,NORAD_CAT_ID,ELEMENT_SET_NO,REV_AT_EPOCH,BSTAR,MEAN_MOTION_DOT,MEAN_MOTION_DDOT"
)

var (
	catalogNumber = regexp.MustCompile(`^[1-9][0-9]{0,8}$`)
	epochFormat   = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?$`)
	decimal       = regexp.MustCompile(`^[+-]?([0-9]+(\.[0-9]*)?|\.[0-9]+)([Ee][+-]?[0-9]+)?$`)
	unsigned      = regexp.MustCompile(`^[0-9]+$`)
	invalidName   = regexp.MustCompile(`[[:cntrl:]]|^[[:space:]]*[=+@-]`)
)

func ValidID(id string) bool { return catalogNumber.MatchString(id) }

// Record 保留源表数字的十进制文本和精度。CSV 省略的固定元数据由 CelesTrak 格式约定给出。
type Record struct {
	NORAD        string `json:"norad_cat_id"`
	Name         string `json:"object_name"`
	ObjectID     string `json:"object_id"`
	Epoch        string `json:"epoch_utc"`
	Motion       string `json:"mean_motion_rev_per_day"`
	Eccentricity string `json:"eccentricity"`
	Inclination  string `json:"inclination_deg"`
	RAAN         string `json:"ra_of_asc_node_deg"`
	Pericenter   string `json:"arg_of_pericenter_deg"`
	Anomaly      string `json:"mean_anomaly_deg"`
}

// Snapshot 的 Source 是本次读取路径。本地文件不能自动认证为在线下载。
type Snapshot struct {
	Record
	Source          string `json:"source"`
	URL             string `json:"source_url,omitempty"`
	Retrieved       string `json:"retrieved_at_utc,omitempty"`
	Hash            string `json:"source_sha256"`
	Frame           string `json:"ref_frame"`
	Theory          string `json:"mean_element_theory"`
	Kind            string `json:"data_kind"`
	Status          string `json:"scientific_status"`
	ParameterSource string `json:"parameter_source"`
	Requirement     string `json:"sat_req_007"`
	StageF          string `json:"stage_f"`
	Raw             []byte `json:"-"`
}

func Read(r io.Reader) (Snapshot, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return Snapshot{}, err
	}
	if len(raw) > maxBytes || !utf8.Valid(raw) {
		return Snapshot{}, fmt.Errorf("仅支持 16 KiB 以内的 UTF-8 单星 CSV")
	}
	reader := csv.NewReader(bytes.NewReader(raw))
	columns, err := reader.Read()
	if err != nil || len(columns) != 17 || strings.Join(columns, ",") != header {
		return Snapshot{}, fmt.Errorf("未找到单星 GP 表头，请核对目录号或 CSV 格式")
	}
	row, err := reader.Read()
	if err != nil {
		return Snapshot{}, fmt.Errorf("缺少完整的 GP 记录")
	}
	if _, err := reader.Read(); err != io.EOF {
		return Snapshot{}, fmt.Errorf("每次只接受一条 GP 记录")
	}
	if err := validate(row, columns); err != nil {
		return Snapshot{}, err
	}
	return Snapshot{
		Record: Record{
			NORAD: row[11], Name: row[0], ObjectID: row[1], Epoch: row[2] + "Z",
			Motion: row[3], Eccentricity: row[4], Inclination: row[5],
			RAAN: row[6], Pericenter: row[7], Anomaly: row[8],
		},
		Source: "local_csv", Hash: fmt.Sprintf("sha256:%x", sha256.Sum256(raw)),
		Frame: "TEME", Theory: "SGP4", Kind: "gp_mean_elements", ParameterSource: "estimated",
		Status: "unverified", Requirement: "not_satisfied", StageF: "not_met", Raw: raw,
	}, nil
}

func validate(row, columns []string) error {
	if !ValidID(row[11]) || row[10] != "U" || invalidName.MatchString(row[0]) || invalidName.MatchString(row[1]) {
		return fmt.Errorf("非公开记录或卫星标识无效")
	}
	if _, err := time.Parse(time.RFC3339Nano, row[2]+"Z"); err != nil || !epochFormat.MatchString(row[2]) {
		return fmt.Errorf("EPOCH 不是有效的 UTC 历元")
	}
	for _, i := range []int{9, 12, 13} {
		if !unsigned.MatchString(row[i]) {
			return fmt.Errorf("%s 必须是非负整数", columns[i])
		}
	}
	for _, i := range []int{3, 4, 5, 6, 7, 8, 14, 15, 16} {
		v, err := strconv.ParseFloat(row[i], 64)
		if err != nil || !decimal.MatchString(row[i]) ||
			i == 3 && v <= 0 || i == 4 && (v < 0 || v >= 1) || i == 5 && (v < 0 || v > 180) ||
			i >= 6 && i <= 8 && (v < 0 || v >= 360) {
			return fmt.Errorf("%s 数值或范围无效", columns[i])
		}
	}
	return nil
}
