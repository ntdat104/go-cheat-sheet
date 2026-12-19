// Bài 09.09 — XML (encoding/xml)
// Nguồn: https://gobyexample.com/xml (mở rộng thêm)
// Chạy:  go run ./lessons/09_text_processing/09_xml
//
// Mục tiêu:
//   - Map struct ↔ XML bằng tag: XMLName, ",attr", ",chardata", ",innerxml", ",comment", "a>b>c", ",omitempty".
//   - Marshal / MarshalIndent / xml.Header và Unmarshal có kiểm tra lỗi.
//   - Đọc XML lớn theo kiểu streaming bằng Decoder.Token + DecodeElement.
//   - Biết các khác biệt quan trọng so với JSON.
package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
)

// Plant được ánh xạ sang XML.
//   - XMLName quyết định tên phần tử (element) đại diện cho struct.
//   - `id,attr`: field Id là THUỘC TÍNH (attribute) chứ không phải phần tử con.
//   - []string Origin → lặp lại nhiều phần tử <origin>.
type Plant struct {
	XMLName xml.Name `xml:"plant"`
	Id      int      `xml:"id,attr"`
	Name    string   `xml:"name"`
	Origin  []string `xml:"origin"`
}

func (p Plant) String() string {
	return fmt.Sprintf("Plant id=%v, name=%v, origin=%v", p.Id, p.Name, p.Origin)
}

// Price minh hoạ ,chardata: nội dung văn bản của phần tử + thuộc tính.
//
//	<price currency="VND">45000</price>
type Price struct {
	Currency string `xml:"currency,attr"`
	Amount   int    `xml:",chardata"`
}

type Book struct {
	XMLName xml.Name `xml:"book"`
	ISBN    string   `xml:"isbn,attr,omitempty"` // omitempty: bỏ thuộc tính nếu rỗng
	Title   string   `xml:"title"`
	Authors []string `xml:"authors>author"` // gom vào <authors><author>..</author></authors>
	Price   Price    `xml:"price"`
	Note    string   `xml:",comment"` // xuất dưới dạng <!-- ... -->
	Secret  string   `xml:"-"`        // bỏ qua
}

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Marshal / Unmarshal ====")
	coffee := &Plant{Id: 27, Name: "Coffee"}
	coffee.Origin = []string{"Ethiopia", "Brazil"}

	// MarshalIndent(v, prefix, indent): prefix " " đặt đầu mỗi dòng, indent "  " cho mỗi cấp.
	out, _ := xml.MarshalIndent(coffee, " ", "  ")
	fmt.Println(string(out))
	// Output:
	//  <plant id="27">
	//    <name>Coffee</name>
	//    <origin>Ethiopia</origin>
	//    <origin>Brazil</origin>
	//  </plant>

	// Header XML chung phải tự nối thêm.
	fmt.Println(xml.Header + string(out))
	// Output:
	// <?xml version="1.0" encoding="UTF-8"?>
	//  <plant id="27">
	//  ...

	// Unmarshal: parse bytes XML vào struct; XML hỏng hoặc không khớp → error mô tả rõ.
	var p Plant
	if err := xml.Unmarshal(out, &p); err != nil {
		panic(err)
	}
	fmt.Println(p) // Output: Plant id=27, name=Coffee, origin=[Ethiopia Brazil]

	tomato := &Plant{Id: 81, Name: "Tomato"}
	tomato.Origin = []string{"Mexico", "California"}

	// Tag `parent>child>plant`: lồng mọi plant vào trong <parent><child>...</child></parent>.
	type Nesting struct {
		XMLName xml.Name `xml:"nesting"`
		Plants  []*Plant `xml:"parent>child>plant"`
	}
	nesting := &Nesting{}
	nesting.Plants = []*Plant{coffee, tomato}
	out, _ = xml.MarshalIndent(nesting, " ", "  ")
	fmt.Println(string(out))
	// Output:
	//  <nesting>
	//    <parent>
	//      <child>
	//        <plant id="27">
	//          ...
	//        </plant>
	//        <plant id="81">
	//          ...
	//        </plant>
	//      </child>
	//    </parent>
	//  </nesting>

	/* ======================= 2. Thêm các loại tag ======================= */
	fmt.Println("\n==== 2. chardata, comment, omitempty, a>b ====")
	book := Book{
		Title:   "Go & XML",
		Authors: []string{"An", "Bình"},
		Price:   Price{Currency: "VND", Amount: 150000},
		Note:    "bản nháp",
		Secret:  "không xuất",
	}
	bb, _ := xml.MarshalIndent(book, "", "  ")
	fmt.Println(string(bb))
	// Output:
	// <book>
	//   <title>Go &amp; XML</title>
	//   <authors>
	//     <author>An</author>
	//     <author>Bình</author>
	//   </authors>
	//   <price currency="VND">150000</price>
	//   <!--bản nháp-->
	// </book>
	// TIP: ký tự đặc biệt (&, <, >) được escape tự động.

	/* ======================= 3. Unmarshal linh hoạt ======================= */
	fmt.Println("\n==== 3. Unmarshal details ====")
	src := `<book isbn="978-1">
	  <title>Học Go</title>
	  <authors><author>Chi</author></authors>
	  <price currency="USD">30</price>
	  <publisher>NXB Trẻ</publisher>
	</book>`
	var b2 Book
	if err := xml.Unmarshal([]byte(src), &b2); err != nil {
		panic(err)
	}
	fmt.Printf("%s | %s | %v | %d %s\n", b2.ISBN, b2.Title, b2.Authors, b2.Price.Amount, b2.Price.Currency)
	// Output: 978-1 | Học Go | [Chi] | 30 USD
	// Phần tử lạ (<publisher>) bị bỏ qua, giống JSON.

	// ,innerxml giữ nguyên XML thô bên trong — tương tự json.RawMessage.
	var raw struct {
		Inner string `xml:",innerxml"`
	}
	xml.Unmarshal([]byte(`<x><a>1</a><b/></x>`), &raw)
	fmt.Println(raw.Inner) // Output: <a>1</a><b/>

	// Lỗi: XML hỏng, hoặc tên phần tử gốc không khớp XMLName.
	var bad Plant
	fmt.Println(xml.Unmarshal([]byte(`<plant><name>x</plant>`), &bad))
	// Output: XML syntax error on line 1: element <name> closed by </plant>
	fmt.Println(xml.Unmarshal([]byte(`<tree id="1"></tree>`), &bad))
	// Output: expected element type <plant> but have <tree>

	/* ======================= 4. Streaming với Decoder ======================= */
	fmt.Println("\n==== 4. Streaming decode ====")
	// Với file XML rất lớn (RSS, sitemap, export dữ liệu), đọc từng token thay vì nạp cả file.
	feed := `<catalog>
	  <plant id="1"><name>Rice</name></plant>
	  <ad>ignore me</ad>
	  <plant id="2"><name>Tea</name><origin>Vietnam</origin></plant>
	</catalog>`
	dec := xml.NewDecoder(strings.NewReader(feed))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
		// Chỉ quan tâm phần tử mở <plant>; giải mã nguyên phần tử đó vào struct.
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "plant" {
			var pl Plant
			if err := dec.DecodeElement(&pl, &se); err != nil {
				panic(err)
			}
			fmt.Println(pl)
		}
	}
	// Output:
	// Plant id=1, name=Rice, origin=[]
	// Plant id=2, name=Tea, origin=[Vietnam]

	/* ======================= 5. Encoder ======================= */
	fmt.Println("\n==== 5. Streaming encode ====")
	enc := xml.NewEncoder(os.Stdout)
	enc.Indent("", "  ")
	if err := enc.Encode(Price{Currency: "EUR", Amount: 9}); err != nil {
		panic(err)
	}
	enc.Close() // Close (Go 1.20+) flush và kiểm tra XML đã đóng đủ thẻ
	fmt.Println()
	// Output: <Price currency="EUR">9</Price>
	// GOTCHA: không có XMLName → tên phần tử lấy theo TÊN KIỂU Go ("Price", viết hoa).

	// GOTCHA so với JSON:
	//   - XML không có kiểu mảng/null: slice = các phần tử lặp lại; không phân biệt nil và rỗng.
	//   - Thứ tự field trong struct = thứ tự phần tử khi Marshal.
	//   - encoding/xml KHÔNG kiểm tra schema (XSD) và không hỗ trợ DTD/entity ngoài.
	// TIP: field `XMLName xml.Name` cũng giúp Unmarshal kiểm tra tên phần tử gốc.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm thuộc tính `lang` cho <title> trong Book (gợi ý: struct Title với ,attr và ,chardata).
//   2. Sửa mục 4 để đếm có bao nhiêu <ad> bị bỏ qua.
//   3. Marshal một map[string]string bằng encoding/xml — chuyện gì xảy ra? Vì sao?
