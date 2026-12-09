package org.pkl.codegen.java

import java.nio.file.Path
import kotlin.io.path.writeText
import org.junit.jupiter.api.Test
import org.junit.jupiter.api.io.TempDir
import org.pkl.config.java.mapper.ValueMapperBuilder
import org.pkl.core.Evaluator
import org.pkl.core.ModuleSource.path

class ScratchExploreTest {
  @TempDir lateinit var tempDir: Path

  private fun gen(vararg mods: Pair<String, String>, getters: Boolean = false): Map<String, String> {
    val ev = Evaluator.preconfigured()
    return mods.associate { (n, t) ->
      val f = tempDir.resolve("$n.pkl"); f.writeText(t)
      val g = JavaCodeGenerator(ev.evaluateSchema(path(f)), JavaCodeGeneratorOptions(generateGetters = getters))
      "/java/" + n + ".java" to g.javaFile
    }
  }

  @Test
  fun explore() {
    val nodes = """
      module my.nodes

      abstract class Base {
        id: String
        parent: this?
      }

      open class Node extends Base {
        children: List<this>
      }

      class Leaf extends Node {
        weight: Int
      }

      class Plain extends Base {}

      open class Unrelated { name: String; other: Unrelated? }

      root: Leaf = new Leaf { id = "r"; weight = 1; children { new Leaf { id = "c"; weight = 2 } }; parent = new Leaf { id = "p"; weight = 3 } }
      anyNode: Node = new Node { id = "n"; parent = new Node { id = "m" }; children { new Node { id = "k" } } }
      nodes: List<Node> = List(new Node { id = "x" }, new Leaf { id = "y"; weight = 5 })
      self: module?
    """.trimIndent()
    val src = gen("nodes" to nodes)
    src.values.forEach { println(it) }
    val classes = InMemoryJavaCompiler.compile(src)
    println(classes.keys)
    val ev = Evaluator.preconfigured()
    val f = tempDir.resolve("nodes.pkl")
    val pm = ev.evaluate(path(f))
    println(pm)
    val mapper = ValueMapperBuilder.preconfigured().build()
    val modCls = classes.getValue("my.Nodes")
    for (prop in listOf("root", "anyNode", "nodes")) {
      try {
        val field = modCls.getField(prop)
        val v: Any? = mapper.map(pm.getProperty(prop), field.genericType)
        println("OK $prop -> $v")
      } catch (e: Throwable) { println("FAIL $prop: $e"); e.printStackTrace(System.out) }
    }
    try { println("MODULE OK " + mapper.map<Any, Any>(pm, modCls)) } catch (e: Throwable) { println("MODULE FAIL $e"); e.printStackTrace(System.out) }

    val base = """
      open module my.base
      parent: module?
      name: String
    """.trimIndent()
    val derived = """
      module my.derived
      extends "base.pkl"
      extra: Int = 1
      name = "d"
    """.trimIndent()
    val src2 = gen("base" to base, "derived" to derived, getters = true)
    src2.values.forEach { println(it) }
    println(InMemoryJavaCompiler.compile(src2).keys)
  }
}
