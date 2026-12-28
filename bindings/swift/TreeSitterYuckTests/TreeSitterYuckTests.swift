import XCTest
import SwiftTreeSitter
import TreeSitterYuck

final class TreeSitterYuckTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_yuck())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading Yuck grammar")
    }
}
