import { Pressable, Text, View } from 'react-native'

const go = (): void => undefined
const extra = { hidden: true }
const count = 2

// @contract kind/element
// @contract fact/element/tag = "Pressable"
// @contract fact/element/form = "component"
// @contract role/element/attributes -> [roleAttr, pressDir, spreadDir, disabledAttr]
// @label roleAttr attribute 34
// @contract kind/attribute at 34
// @contract fact/*/name on attribute at 34 = "accessibilityRole"
// @contract role/attribute/value at 34 -> buttonLit
// @label buttonLit literal 52
// @label pressDir directive 61
// @contract kind/directive at 61
// @contract fact/*/name on directive at 61 = "bind"
// @contract role/directive/argument at 61 -> pressArg
// @label pressArg reference 61
// @contract role/directive/value at 61 -> goRef
// @label goRef reference 70
// @contract link/directive/body at 61 -> buttonEl
// @label buttonEl element 23
// @label spreadDir directive 74
// @contract role/directive/value at 74 -> extraRef
// @label extraRef reference 78
// @label disabledAttr attribute 85
export const button = <Pressable accessibilityRole="button" onPress={go} {...extra} disabled />

// @contract kind/element at 21
// @label viewEl element 21
// @contract fact/element/tag at 21 = "View"
// @contract role/element/children at 21 -> [totalText, countExpr, textEl]
// @label totalText text 27
// @contract kind/text at 27
// @contract fact/text/value at 27 = "Total"
// @label countExpr embedded-expression 33
// @contract kind/embedded-expression
// @contract role/embedded-expression/expression -> countRef
// @label countRef reference 34
// @label textEl element 40
export const list = <View>Total {count}<Text>done</Text></View>

// @contract kind/element at 22
// @label fragmentEl element 22
// @contract role/element/children at 22 -> [innerEl]
// @label innerEl element 24
export const group = <><Text /></>
